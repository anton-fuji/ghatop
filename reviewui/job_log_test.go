package reviewui

import (
	"errors"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestJobLogSharesTheDisplayedMatrixInstance(t *testing.T) {
	view := review.DefaultView()
	view.Source, view.Repo = "github", "team/project"
	first := review.Check{Name: "test (go1)", State: review.Failing, RunID: 7, JobID: 21}
	second := review.Check{Name: "test (go2)", State: review.Failing, RunID: 7, JobID: 22}
	other := review.Check{Name: "lint", State: review.Failing, RunID: 7, JobID: 23}
	pr := review.PR{Number: 9, Checks: []review.Check{first, second, other}, Workflows: []review.Workflow{{
		RunID: 7, HasGraph: true, Jobs: []review.Job{
			{ID: "test", Checks: []review.Check{first, second}},
			{ID: "lint", Checks: []review.Check{other}},
		},
	}}}
	a := app{Options: Options{View: view}, selected: pr.Number, prs: []review.PR{pr},
		tab: checksTab, detailFocus: true, pages: make(map[pageKey]pageData)}
	a.openJobLog()
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 21 {
		t.Fatalf("unexpected initial log: %+v", a.jobLog)
	}
	firstKey := a.jobLog.key()
	if got := a.selectedFailures(); len(got) != 0 {
		t.Fatalf("log still loading can be shared: %+v", got)
	}
	a.pages[firstKey] = pageData{err: errors.New("Actions job no longer matches the selected run")}
	if got := a.selectedFailures(); len(got) != 0 {
		t.Fatalf("a log fetch error allowed a report: %+v", got)
	}
	a.pages[firstKey] = pageData{log: review.JobLog{FailedStep: "Run old tests"}}
	a.handleJobLogKey(']')
	secondKey := a.jobLog.key()
	if secondKey == firstKey {
		t.Fatal("matrix instances share a cache key")
	}
	a.pages[secondKey] = pageData{log: review.JobLog{FailedStep: "Run new tests"}}
	a.runReplaced = true
	got := a.selectedFailures()
	if len(got) != 1 || got[0].Check.JobID != 22 || got[0].FailedStep != "Run new tests" {
		t.Fatalf("unexpected log report: %+v", got)
	}
	a.handleJobLogKey(27)
	a.runReplaced = false
	got = a.selectedFailures()
	if len(got) != 3 {
		t.Fatalf("Checks should still share the run: %+v", got)
	}
	a.moveCheckJob('}')
	a.openJobLog()
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 23 {
		t.Fatalf("navigation did not choose the next failed job: %+v", a.jobLog)
	}
}
