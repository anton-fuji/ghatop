package review

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"
)

type githubPR struct {
	IsCrossRepository                                *bool
	Number                                           int
	Title, HeadRefName, HeadRefOid, BaseRefName, URL string
	Author                                           struct{ Login string }
	ReviewRequests                                   []struct{ Login, Name, Slug string }
	StatusCheckRollup                                []struct{ Name, Context, Status, Conclusion, State, WorkflowName, DetailsURL, TargetURL string }
	IsDraft                                          bool
	ReviewDecision, MergeStateStatus                 string
	Labels                                           []struct{ Name string }
	Assignees                                        []struct{ Login string }
	ChangedFiles, Additions, Deletions               int
	CreatedAt, UpdatedAt                             time.Time
}

const (
	searchWindow     = 1000 // Maximum matches in one GitHub Search query.
	githubPollFields = "number,title,author,headRefName,isCrossRepository,headRefOid,baseRefName,url,statusCheckRollup,isDraft,reviewDecision,mergeStateStatus,createdAt,updatedAt"
	githubFullFields = githubPollFields + ",reviewRequests,labels,assignees,changedFiles,additions,deletions"
)

func fetchGitHub(ctx context.Context, view View) ([]PR, error) {
	return readGitHubPRs(ctx, view, githubFullFields)
}

// RefreshGitHub polls CI for every open PR. previous must be the last
// successful snapshot for the same repository and scope. If fullNext is
// true, use the normal full source on the next tick to avoid repeated
// double fetches on busy repositories.
func RefreshGitHub(ctx context.Context, view View, previous []PR) (prs []PR, fullNext bool, err error) {
	if len(previous) == 0 {
		prs, err = fetchGitHub(ctx, view)
		return prs, false, err
	}
	byNumber := make(map[int]*PR, len(previous))
	for i := range previous {
		pr := &previous[i]
		if pr.HeadOID == "" || pr.UpdatedAt.IsZero() || !pr.HasDiffStats {
			prs, err = fetchGitHub(ctx, view)
			return prs, false, err
		}
		byNumber[pr.Number] = pr
	}
	prs, err = readGitHubPRs(ctx, view, githubPollFields)
	if err != nil {
		return nil, false, err
	}
	changed := -1
	for i := range prs {
		pr := &prs[i]
		old := byNumber[pr.Number]
		if old == nil || !old.UpdatedAt.Equal(pr.UpdatedAt) || old.HeadOID != pr.HeadOID || old.Base != pr.Base {
			// One extra list pass covers any number of changes without
			// issuing one request per PR. Preserve search scope as well.
			if changed >= 0 || view.Scope == "requested" || len(prs) == 1 {
				prs, err = fetchGitHub(ctx, view)
				return prs, true, err
			}
			changed = i
			continue
		}
		pr.Reviewers, pr.Labels, pr.Assignees = old.Reviewers, old.Labels, old.Assignees
		pr.ChangedFiles, pr.Added, pr.Deleted = old.ChangedFiles, old.Added, old.Deleted
	}
	if changed < 0 {
		return prs, false, nil
	}
	latest, err := readOpenGitHubPR(ctx, view, prs[changed].Number)
	if err != nil {
		return nil, true, err
	}
	if latest == nil {
		prs = append(prs[:changed], prs[changed+1:]...)
	} else {
		prs[changed] = *latest
	}
	return prs, true, nil
}

// Read one changed PR as an entire snapshot so checks and routing agree
// even if a commit landed between calls. A nil PR has since closed.
func readOpenGitHubPR(ctx context.Context, view View, number int) (*PR, error) {
	data, err := runGitHubRead(ctx, "pr", "view", strconv.Itoa(number), "--repo", view.Repo, "--json", githubFullFields+",state")
	if err != nil {
		return nil, err
	}
	var latest struct {
		githubPR
		State string
	}
	if err := json.Unmarshal(data, &latest); err != nil {
		return nil, fmt.Errorf("decode GitHub PR #%d: %w", number, err)
	}
	if latest.Number != number {
		return nil, fmt.Errorf("GitHub returned the wrong PR for #%d", number)
	}
	switch latest.State {
	case "OPEN":
		pr := latest.pullRequest(view.Repo)
		return &pr, nil
	case "MERGED", "CLOSED":
		return nil, nil
	default:
		return nil, fmt.Errorf("invalid state for GitHub PR #%d", number)
	}
}

func readGitHubPRs(ctx context.Context, view View, fields string) ([]PR, error) {
	var prs []PR
	seen := make(map[int]bool)
	var cutoff time.Time
	for {
		records, err := listGitHubPRs(ctx, view, cutoff, fields)
		if err != nil {
			return nil, err
		}
		for _, item := range records {
			if item.Number <= 0 {
				return nil, fmt.Errorf("GitHub returned an invalid pull request number")
			}
			if seen[item.Number] {
				continue
			}
			seen[item.Number] = true
			prs = append(prs, item.pullRequest(view.Repo))
		}
		if view.Scope != "requested" || len(records) < searchWindow {
			return prs, nil
		}
		// Search stops at 1,000 matches. Include the oldest second again so
		// simultaneous PRs on either side of the boundary are not skipped.
		next := records[len(records)-1].CreatedAt.UTC().Truncate(time.Second)
		if next.IsZero() || (!cutoff.IsZero() && !next.Before(cutoff)) {
			return nil, fmt.Errorf("GitHub review search could not advance past %d PRs (try --scope all)", len(prs))
		}
		cutoff = next
	}
}

func listGitHubPRs(ctx context.Context, view View, cutoff time.Time, fields string) ([]githubPR, error) {
	// gh follows cursors internally. --limit is the overall result count,
	// not the page size. PR numbers are positive GraphQL Int values.
	limit := math.MaxInt32
	if view.Scope == "requested" {
		limit = searchWindow
	}
	args := []string{"pr", "list", "--repo", view.Repo, "--limit", strconv.Itoa(limit), "--state", "open",
		"--json", fields}
	if view.Scope == "requested" {
		query := "review-requested:@me sort:created-desc"
		if !cutoff.IsZero() {
			query += " created:<=" + cutoff.Format(time.RFC3339)
		}
		args = append(args, "--search", query)
	}
	out, err := runGitHubRead(ctx, args...)
	if err != nil {
		return nil, err
	}
	var records []githubPR
	if err := json.Unmarshal(out, &records); err != nil {
		return nil, fmt.Errorf("decode GitHub PRs: %w", err)
	}
	if records == nil {
		return nil, fmt.Errorf("GitHub PR list missing from response")
	}
	return records, nil
}

func (item githubPR) pullRequest(repo string) PR {
	pr := PR{CrossRepository: item.IsCrossRepository == nil || *item.IsCrossRepository, Number: item.Number, Title: item.Title, Author: item.Author.Login,
		Head: item.HeadRefName, HeadOID: item.HeadRefOid, Base: item.BaseRefName, URL: item.URL,
		Draft: item.IsDraft, ReviewDecision: item.ReviewDecision, MergeState: item.MergeStateStatus,
		ChangedFiles: item.ChangedFiles, Added: item.Additions, Deleted: item.Deletions, HasDiffStats: true,
		UpdatedAt: item.UpdatedAt}
	for _, label := range item.Labels {
		pr.Labels = append(pr.Labels, label.Name)
	}
	for _, assignee := range item.Assignees {
		pr.Assignees = append(pr.Assignees, assignee.Login)
	}
	for _, reviewer := range item.ReviewRequests {
		if label := first(reviewer.Login, reviewer.Slug, reviewer.Name); label != "" {
			pr.Reviewers = append(pr.Reviewers, label)
		}
	}
	for _, check := range item.StatusCheckRollup {
		name := first(check.Name, check.Context, "CI")
		outcome := first(check.Conclusion, check.State, check.Status)
		checkURL := first(check.DetailsURL, check.TargetURL)
		runID := actionRunID(repo, checkURL)
		pr.Checks = append(pr.Checks, Check{Name: name, State: checkState(outcome), Outcome: outcome,
			Workflow: check.WorkflowName, RunID: runID, JobID: actionsJobID(runID, checkURL), URL: checkURL})
	}
	return pr
}
