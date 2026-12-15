package actionsview

import (
	"context"

	"github.com/anton-fuji/ghatop/review"
)

type Result struct {
	parent *review.RepositoryRun
	Runs   []review.RepositoryRun
	Jobs   []review.RepositoryJob
	Err    error
}

// Load uses a snapshot of the pinned run. A zero row requests recent runs.
func Load(ctx context.Context, view review.View, parent Row) Result {
	if parent.ID == 0 {
		runs, err := review.RecentRuns(ctx, view)
		return Result{Runs: runs, Err: err}
	}
	return refreshJobList(ctx, view, parent)
}

// Avoid a second API call on every tick. Refresh the parent when all jobs
// finish or a newer attempt appears. Only the run API can confirm completion.
func refreshJobList(ctx context.Context, view review.View, parent Row) Result {
	jobs, err := review.LoadRunJobs(ctx, view, parent.ID)
	result := Result{Jobs: jobs, Err: err}
	if err != nil || len(jobs) == 0 {
		return result
	}
	complete, newer := true, false
	for _, job := range jobs {
		complete = complete && job.Status == "completed"
		newer = newer || job.Attempt > parent.Attempt
	}
	if newer || (complete && parent.Status != "completed") {
		run, err := review.LoadRepositoryRun(ctx, view, parent.ID)
		if err != nil {
			return Result{Err: err}
		}
		result.parent = &run
	}
	return result
}
