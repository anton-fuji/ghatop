package review

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func fetchGitHub(ctx context.Context, view View) ([]PR, error) {
	args := []string{"pr", "list", "--repo", view.Repo, "--limit", "20", "--state", "open",
		"--json", "number,title,author,headRefName,isCrossRepository,headRefOid,baseRefName,url,reviewRequests,statusCheckRollup,isDraft,reviewDecision,mergeStateStatus,labels,assignees,changedFiles,additions,deletions,updatedAt"}
	if view.Scope == "requested" {
		args = append(args, "--search", "review-requested:@me")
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
	var records []struct {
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
		UpdatedAt                                        time.Time
	}
	if err := json.Unmarshal(out, &records); err != nil {
		return nil, fmt.Errorf("decode GitHub PRs: %w", err)
	}
	prs := make([]PR, 0, len(records))
	for _, item := range records {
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
			runID := actionRunID(view.Repo, checkURL)
			pr.Checks = append(pr.Checks, Check{Name: name, State: checkState(outcome), Outcome: outcome,
				Workflow: check.WorkflowName, RunID: runID, JobID: actionsJobID(runID, checkURL), URL: checkURL})
		}
		prs = append(prs, pr)
	}
	return prs, nil
}
