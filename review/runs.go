package review

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// RepositoryRun is a workflow execution, including events with no associated PR.
type RepositoryRun struct {
	WorkflowID                      int64  `json:"workflow_id"`
	Attempt                         int    `json:"run_attempt"`
	Number                          int64  `json:"run_number"`
	Title                           string `json:"display_title"`
	HeadSHA                         string `json:"head_sha"`
	ID                              int64
	Name, Event, Status, Conclusion string
	Branch                          string    `json:"head_branch"`
	Created                         time.Time `json:"created_at"`
	Started                         time.Time `json:"run_started_at"`
	Updated                         time.Time `json:"updated_at"`
}

func (r RepositoryRun) State() Filter { return checkState(r.Conclusion) }

func RecentRuns(ctx context.Context, view View) ([]RepositoryRun, error) {
	if view.Source != "github" || view.Validate() != nil {
		return nil, fmt.Errorf("Actions requires a GitHub repository")
	}
	var response struct {
		Runs []RepositoryRun `json:"workflow_runs"`
	}
	if err := historyRead(ctx, "repos/"+view.Repo+"/actions/runs?per_page=30", "", &response); err != nil {
		return nil, err
	}
	if response.Runs == nil {
		return nil, fmt.Errorf("missing workflow_runs")
	}
	seen := make(map[int64]bool)
	for i := range response.Runs {
		run := &response.Runs[i]
		if run.ID <= 0 || seen[run.ID] {
			return nil, fmt.Errorf("invalid or duplicate Actions run ID")
		}
		seen[run.ID] = true
		run.cleanLabels()
	}
	return response.Runs, nil
}

// Duration estimates completed runs using the last update timestamp. The run
// listing has no completion timestamp. Queued and untimed runs return zero.
func (r RepositoryRun) Duration(now time.Time) time.Duration {
	return actionsDuration(r.Status, r.Conclusion, r.Started, r.Updated, now)
}

// RepositoryJob identifies a single job, including one matrix entry.
type RepositoryJob struct {
	ID         int64
	RunID      int64 `json:"run_id"`
	Attempt    int   `json:"run_attempt"`
	Name       string
	Status     string
	Conclusion string
	Created    time.Time `json:"created_at"`
	Started    time.Time `json:"started_at"`
	Completed  time.Time `json:"completed_at"`
}

func (j RepositoryJob) State() Filter { return checkState(j.Conclusion) }

// Duration returns the elapsed execution time, excluding queue time.
func (j RepositoryJob) Duration(now time.Time) time.Duration {
	return actionsDuration(j.Status, j.Conclusion, j.Started, j.Completed, now)
}

func actionsDuration(status, conclusion string, start, end, now time.Time) time.Duration {
	if start.IsZero() || conclusion == "skipped" {
		return 0
	}
	if status == "in_progress" {
		end = now
	} else if status != "completed" && conclusion == "" {
		return 0
	}
	return max(0, end.Sub(start))
}

func (r *RepositoryRun) cleanLabels() {
	r.Name = cleanRunLabel(r.Name)
	r.Title = cleanRunLabel(r.Title)
	r.Branch = cleanRunLabel(r.Branch)
}

func cleanRunLabel(label string) string {
	return strings.TrimSpace(strings.ReplaceAll(cleanJobLogLine(label), "\t", " "))
}

// LoadRunJobs fetches the latest jobs for a workflow run. Reject inconsistent
// pages so a selection cannot silently move to another run or job.
func LoadRunJobs(ctx context.Context, view View, runID int64) ([]RepositoryJob, error) {
	owner, repo, ok := strings.Cut(view.Repo, "/")
	if view.Source != "github" || !ok || !validName(owner) || !validName(repo) || runID <= 0 {
		return nil, fmt.Errorf("Actions job listing requires a GitHub workflow run")
	}
	var jobs []RepositoryJob
	seen := make(map[int64]bool)
	for page := 1; ; page++ {
		path := fmt.Sprintf("repos/%s/actions/runs/%d/jobs?filter=latest&per_page=100&page=%d", view.Repo, runID, page)
		raw, limited, _, err := readJobLogEndpoint(ctx, path, 16<<20, false)
		if err != nil {
			return nil, fmt.Errorf("read Actions jobs: %w", err)
		}
		if limited {
			return nil, fmt.Errorf("Actions jobs page exceeds the size limit")
		}
		var result struct {
			Total *int `json:"total_count"`
			Jobs  []RepositoryJob
		}
		if err := json.Unmarshal(raw, &result); err != nil {
			return nil, fmt.Errorf("decode Actions jobs: %w", err)
		}
		if result.Jobs == nil {
			return nil, fmt.Errorf("Actions jobs missing from response")
		}
		for _, job := range result.Jobs {
			if job.RunID != runID || job.ID <= 0 {
				return nil, fmt.Errorf("Actions job does not match the selected run")
			}
			if seen[job.ID] {
				return nil, fmt.Errorf("Actions jobs changed during pagination")
			}
			seen[job.ID] = true
			job.Name = cleanRunLabel(job.Name)
			jobs = append(jobs, job)
		}
		if result.Total == nil {
			if len(result.Jobs) < 100 {
				return jobs, nil
			}
			continue
		}
		if len(jobs) == *result.Total {
			return jobs, nil
		}
		if len(result.Jobs) == 0 || len(jobs) > *result.Total {
			return nil, fmt.Errorf("incomplete Actions jobs response")
		}
	}
}
