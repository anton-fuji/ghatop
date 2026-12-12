package review

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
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

const searchWindow = 1000 // Maximum matches in one GitHub Search query.

func fetchGitHub(ctx context.Context, view View) ([]PR, error) {
	var prs []PR
	seen := make(map[int]bool)
	var cutoff time.Time
	for {
		records, err := listGitHubPRs(ctx, view, cutoff)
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

func listGitHubPRs(ctx context.Context, view View, cutoff time.Time) ([]githubPR, error) {
	// gh follows cursors internally. --limit is the overall result count,
	// not the page size. PR numbers are positive GraphQL Int values.
	limit := math.MaxInt32
	if view.Scope == "requested" {
		limit = searchWindow
	}
	args := []string{"pr", "list", "--repo", view.Repo, "--limit", strconv.Itoa(limit), "--state", "open",
		"--json", "number,title,author,headRefName,isCrossRepository,headRefOid,baseRefName,url,reviewRequests,statusCheckRollup,isDraft,reviewDecision,mergeStateStatus,labels,assignees,changedFiles,additions,deletions,createdAt,updatedAt"}
	if view.Scope == "requested" {
		query := "review-requested:@me sort:created-desc"
		if !cutoff.IsZero() {
			query += " created:<=" + cutoff.Format(time.RFC3339)
		}
		args = append(args, "--search", query)
	}
	cmd := exec.CommandContext(ctx, "gh", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if stderr.Len() > 0 {
			return nil, fmt.Errorf("gh: %s", strings.TrimSpace(strings.SplitN(stderr.String(), "\n", 2)[0]))
		}
		return nil, fmt.Errorf("gh: %w", err)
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
