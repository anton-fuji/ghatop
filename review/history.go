package review

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
)

// History contains completed runs of one workflow on a single head branch,
// oldest first. Job names include matrix labels.
type History struct {
	Runs []HistoryRun
	// Immutable identity of the selected run. History may also contain runs
	// newer than it, so the newest result cannot serve as its identity.
	repo  string
	runID int64
	demo  bool
}

// HistoryRun keeps the latest attempt separate from optional rerun evidence.
type HistoryRun struct {
	ID           int64
	HeadSHA      string
	Attempt      int
	Duration     time.Duration // First job creation to final completion, or zero if unknown.
	Jobs         []Check
	PreviousJobs []Check // Only Radar loads the immediately preceding attempt.
}

const historySize = 8

type historyRunInfo struct {
	ID         int64
	WorkflowID int64              `json:"workflow_id"`
	Attempt    int                `json:"run_attempt"`
	HeadSHA    string             `json:"head_sha"`
	Head       string             `json:"head_branch"`
	Repository struct{ ID int64 } `json:"head_repository"`
	Created    time.Time          `json:"created_at"`
	Status     string
}

// LoadHistory is an on-demand read. Cache mutable listings briefly and key the
// longer-lived job cache by attempt so a rerun cannot reuse its predecessor.
func LoadHistory(ctx context.Context, view View, pr PR, workflow Workflow) (History, error) {
	return loadHistory(ctx, view, pr, workflow, "1m")
}

// RefreshHistory bypasses the CLI cache for the run and the mutable list.
// Completed attempt data remains addressable by the same immutable key.
func RefreshHistory(ctx context.Context, view View, pr PR, workflow Workflow) (History, error) {
	return loadHistory(ctx, view, pr, workflow, "")
}

func loadHistory(ctx context.Context, view View, pr PR, workflow Workflow, ttl string) (History, error) {
	if view.Source == "demo" {
		h := demoHistory(workflow)
		h.demo, h.runID = true, workflow.RunID
		return h, nil
	}
	owner, repo, ok := strings.Cut(view.Repo, "/")
	if view.Source != "github" || !ok || !validName(owner) || !validName(repo) || workflow.RunID <= 0 || pr.Head == "" {
		return History{}, fmt.Errorf("Actions history requires a GitHub workflow run and branch")
	}
	prefix := "repos/" + view.Repo + "/actions"
	var selected historyRunInfo
	if err := historyRead(ctx, fmt.Sprintf("%s/runs/%d", prefix, workflow.RunID), ttl, &selected); err != nil {
		return History{}, err
	}
	if selected.ID != workflow.RunID || selected.WorkflowID <= 0 || selected.Head != pr.Head || selected.Repository.ID <= 0 {
		return History{}, fmt.Errorf("cannot verify the selected Actions run and branch")
	}

	// GitHub's branch filter alone can include identically named branches
	// from unrelated forks. Only consider runs from the same head repository.
	var list struct {
		Runs []historyRunInfo `json:"workflow_runs"`
	}
	path := fmt.Sprintf("%s/workflows/%d/runs?branch=%s&status=completed&per_page=100", prefix, selected.WorkflowID, url.QueryEscape(pr.Head))
	if err := historyRead(ctx, path, ttl, &list); err != nil {
		return History{}, err
	}
	if list.Runs == nil {
		return History{}, fmt.Errorf("Actions runs missing from history")
	}
	slices.SortFunc(list.Runs, func(a, b historyRunInfo) int {
		if byTime := b.Created.Compare(a.Created); byTime != 0 {
			return byTime
		}
		return cmp.Compare(b.ID, a.ID)
	})

	history := History{repo: view.Repo, runID: workflow.RunID}
	seen := make(map[int64]bool)
	for _, run := range list.Runs {
		if run.Status != "completed" || run.WorkflowID != selected.WorkflowID || run.Head != pr.Head || run.Repository.ID != selected.Repository.ID || seen[run.ID] {
			continue
		}
		if run.ID <= 0 || run.Attempt <= 0 {
			return History{}, fmt.Errorf("invalid Actions history run")
		}
		seen[run.ID] = true
		item, err := historyAttempt(ctx, prefix, run)
		if err != nil {
			return History{}, err
		}
		history.Runs = append(history.Runs, item)
		if len(history.Runs) == historySize {
			break
		}
	}
	slices.Reverse(history.Runs)
	return history, nil
}

// LoadRadar only fetches the previous attempt for runs that were retried.
// Counting retries as independent samples would skew the pass rates.
func LoadRadar(ctx context.Context, view View, pr PR, workflow Workflow) (History, error) {
	history, err := LoadHistory(ctx, view, pr, workflow)
	if err != nil {
		return History{}, err
	}
	return history.WithPreviousAttempts(ctx, workflow)
}

// WithPreviousAttempts enriches a snapshot without changing the run slice
// used by the history table or by a comparison in progress.
func (history History) WithPreviousAttempts(ctx context.Context, workflow Workflow) (History, error) {
	if history.runID != workflow.RunID || (!history.demo && history.repo == "") {
		return History{}, fmt.Errorf("unverified history for radar")
	}
	history.Runs = slices.Clone(history.Runs)
	if history.demo {
		if len(history.Runs) != historySize || len(workflow.Jobs) != len(history.Runs[6].Jobs) {
			return History{}, fmt.Errorf("invalid demo history")
		}
		// The seventh run passed after a failed attempt.
		run := &history.Runs[6]
		for i, job := range workflow.Jobs {
			if job.ID == "check-1" {
				run.Attempt = 2
				previous := run.Jobs[i]
				previous.State, previous.Outcome = Failing, "failure"
				run.PreviousJobs = []Check{previous}
			}
		}
		return history, nil
	}
	prefix := "repos/" + history.repo + "/actions"
	for i := range history.Runs {
		run := &history.Runs[i]
		if run.Attempt > 1 {
			previous, err := historyAttempt(ctx, prefix, historyRunInfo{ID: run.ID, Attempt: run.Attempt - 1})
			if err != nil {
				return History{}, err
			}
			run.PreviousJobs = previous.Jobs
		}
	}
	return history, nil
}

func historyRead(ctx context.Context, path, ttl string, result any) error {
	var flags []string
	if ttl != "" {
		flags = []string{"--cache", ttl}
	}
	raw, limited, _, err := readJobLogEndpoint(ctx, path, 16<<20, false, flags...)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("read Actions history: %w", err)
	}
	if limited {
		return fmt.Errorf("Actions history page exceeds the size limit")
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return fmt.Errorf("decode Actions history: %w", err)
	}
	return nil
}

func historyAttempt(ctx context.Context, prefix string, run historyRunInfo) (HistoryRun, error) {
	item := HistoryRun{ID: run.ID, HeadSHA: run.HeadSHA, Attempt: run.Attempt}
	seen := make(map[int64]bool)
	var start, end time.Time
	for page := 1; ; page++ {
		path := fmt.Sprintf("%s/runs/%d/attempts/%d/jobs?per_page=100&page=%d", prefix, run.ID, run.Attempt, page)
		var result struct {
			Total int `json:"total_count"`
			Jobs  []actionsReplayJob
		}
		if err := historyRead(ctx, path, "24h", &result); err != nil {
			return HistoryRun{}, err
		}
		if result.Jobs == nil || len(result.Jobs) == 0 && len(item.Jobs) < result.Total {
			return HistoryRun{}, fmt.Errorf("incomplete Actions history jobs")
		}
		for _, job := range result.Jobs {
			// The attempt-specific API may omit run_attempt on individual jobs.
			wrongAttempt := job.Attempt != 0 && job.Attempt != run.Attempt
			if job.ID <= 0 || seen[job.ID] || job.RunID != run.ID || wrongAttempt || !job.finished() {
				return HistoryRun{}, fmt.Errorf("Actions history job does not match the completed attempt")
			}
			seen[job.ID] = true
			// Keep matrix suffixes intact even on long names; the UI handles clipping.
			name := strings.TrimSpace(strings.ReplaceAll(cleanJobLogLine(job.Name), "\t", " "))
			if name == "" {
				return HistoryRun{}, fmt.Errorf("Actions history job name missing")
			}
			item.Jobs = append(item.Jobs, Check{
				Name: name, State: checkState(job.Conclusion), Outcome: strings.ToLower(job.Conclusion),
				RunID: run.ID, JobID: job.ID,
			})
			t := job.Created
			if t.IsZero() {
				t = job.Started
			}
			if !t.IsZero() && (start.IsZero() || t.Before(start)) {
				start = t
			}
			if job.Completed.After(end) {
				end = job.Completed
			}
		}
		if len(item.Jobs) >= result.Total {
			break
		}
	}
	if !start.IsZero() && end.After(start) {
		item.Duration = end.Sub(start)
	}
	return item, nil
}

func demoHistory(workflow Workflow) History {
	var h History
	seconds := [historySize]int{23, 26, 32, 22, 24, 29, 31, 37}
	for i, s := range seconds {
		item := HistoryRun{ID: int64(i + 1), Attempt: 1, Duration: time.Duration(s) * time.Second}
		failed := false
		for _, job := range workflow.Jobs {
			outcome := "success"
			if job.ID == "check-1" && (i == 2 || i == 5 || i == 7 && job.State == Failing) {
				outcome = "failure"
				failed = true
			}
			if job.ID == "report" && failed {
				outcome = "skipped"
			}
			item.Jobs = append(item.Jobs, Check{RunID: item.ID, Name: job.Name, State: checkState(outcome), Outcome: outcome})
		}
		h.Runs = append(h.Runs, item)
	}
	// For completed demo runs, line up the newest timing with Replay.
	if !slices.ContainsFunc(workflow.Jobs, func(job Job) bool { return job.State == Pending }) {
		h.Runs[len(h.Runs)-1].Duration = demoReplay(workflow).Duration
	}
	return h
}
