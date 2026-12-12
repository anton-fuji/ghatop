package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestDispatchCheckpointsBeforeParallelSends(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	a.Queue(review.CIFailures(a.prs[:2]), true)
	started := make(chan string, 2)
	results := make(chan Result, 2)
	release := make(chan struct{})
	defer close(release)
	send := func(ctx context.Context, job task) error {
		if _, ok := ctx.Deadline(); !ok {
			return errors.New("missing delivery timeout")
		}
		raw, err := os.ReadFile(a.store.path)
		if err != nil {
			return err
		}
		var state snapshot
		if err := json.Unmarshal(raw, &state); err != nil {
			return err
		}
		if len(state.InFlight) != 4 {
			return fmt.Errorf("checkpoint has %d jobs, want 4", len(state.InFlight))
		}
		started <- job.agent
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	a.dispatch(t.Context(), a.prs, results, send)
	agents := map[string]bool{}
	for range 2 {
		select {
		case agent := <-started:
			agents[agent] = true
		case result := <-results:
			t.Fatal(result)
		case <-time.After(3 * time.Second):
			t.Fatal("independent destinations were blocked")
		}
	}
	if !agents["t1"] || !agents["t2"] {
		t.Fatal(agents)
	}
	release <- struct{}{}
	release <- struct{}{}
	for range 2 {
		report, ok := a.Finish(<-results)
		if !ok || report.Count != 2 || !report.Manual || report.Status != delivered {
			t.Fatal(report)
		}
	}
}

func TestDispatchStopsOnSnapshotWriteError(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "named")
	a.Queue(review.CIFailures(a.prs[:1]), true)
	a.store.path = filepath.Join(t.TempDir(), "missing", "data.json")
	send := func(context.Context, task) error { t.Error("sent after checkpoint failed"); return nil }
	results := make(chan Result, 1)
	if agent, _ := a.dispatch(t.Context(), a.prs, results, send); agent != "" || a.Err() == nil {
		t.Fatal(agent, a.Err())
	}
}

func TestFixedDestinationBatchAndManualRetry(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "named")
	var checks []review.Check
	for i := 1; i <= maxChecks+1; i++ {
		checks = append(checks, review.Check{State: review.Failing, JobID: int64(i)})
	}
	a.prs[0].Checks = checks
	failures := review.CIFailures(a.prs[:1])
	a.Queue(failures, true)
	if tasks := a.takeRoutes(); len(tasks) != 1 || len(tasks[0].failures) != maxChecks {
		t.Fatal(tasks)
	}
	a.Finish(Result{Agent: "named", Err: review.ErrAgentBusy})
	a.Queue(failures, false)
	if !a.HasRetry() || len(a.queue) != 1 {
		t.Fatal("manual retry was lost or duplicated")
	}
	a.Retry()
	if a.HasRetry() {
		t.Fatal("still scheduled after retry")
	}
	if pending := a.takeRoutes(); len(pending) != 1 || len(pending[0].failures) != 1 {
		t.Fatal(pending)
	}
	a.Finish(Result{Agent: "named"})
	a.prs[0].Checks = checks[1:]
	pending := a.takeRoutes()
	if len(pending) != 1 || len(pending[0].failures) != maxChecks-1 || pending[0].failures[0].Check.JobID != 2 {
		t.Fatal("retried stale job")
	}
}
