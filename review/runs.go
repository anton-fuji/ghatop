package review

import (
	"context"
	"fmt"
	"time"
)

// RepositoryRun is a workflow execution, including events with no associated PR.
type RepositoryRun struct {
	ID                              int64
	Name, Event, Status, Conclusion string
	Branch                          string    `json:"head_branch"`
	Created                         time.Time `json:"created_at"`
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
	return response.Runs, nil
}
