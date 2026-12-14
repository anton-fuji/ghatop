package review

import (
	"context"
	"fmt"
)

// LoadRepositoryRun reads a single current run, even outside the recent runs window.
func LoadRepositoryRun(ctx context.Context, view View, runID int64) (RepositoryRun, error) {
	if view.Source != "github" || view.Validate() != nil || runID <= 0 {
		return RepositoryRun{}, fmt.Errorf("expected a GitHub repository and a positive run ID")
	}
	var run RepositoryRun
	if err := historyRead(ctx, fmt.Sprintf("repos/%s/actions/runs/%d", view.Repo, runID), "", &run); err != nil {
		return RepositoryRun{}, err
	}
	if run.ID != runID {
		return RepositoryRun{}, fmt.Errorf("%w: run ID mismatch", ErrActionChanged)
	}
	run.Name = cleanRunLabel(run.Name)
	run.Branch = cleanRunLabel(run.Branch)
	return run, nil
}

// LoadRepositoryJob resolves the parent run of a verified job ID.
func LoadRepositoryJob(ctx context.Context, view View, jobID int64) (RepositoryJob, error) {
	if view.Source != "github" || view.Validate() != nil || jobID <= 0 {
		return RepositoryJob{}, fmt.Errorf("expected a GitHub repository and a positive job ID")
	}
	var job RepositoryJob
	if err := historyRead(ctx, fmt.Sprintf("repos/%s/actions/jobs/%d", view.Repo, jobID), "", &job); err != nil {
		return RepositoryJob{}, err
	}
	if job.ID != jobID || job.RunID <= 0 {
		return RepositoryJob{}, fmt.Errorf("%w: job or run ID mismatch", ErrActionChanged)
	}
	job.Name = cleanRunLabel(job.Name)
	return job, nil
}
