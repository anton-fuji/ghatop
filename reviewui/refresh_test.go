package reviewui

import (
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestRefreshIntervalDoesNotRequireAnAgent(t *testing.T) {
	opts := Options{View: review.View{Source: "github"}, RefreshInterval: 5 * time.Second}
	if err := opts.validateCI(); err != nil || (&app{Options: opts}).pollInterval() != 5*time.Second {
		t.Fatalf("view-only polling is unavailable: %v", err)
	}
	opts.Agent, opts.WatchCI = "triage", 45*time.Second
	if err := opts.validateCI(); err != nil || (&app{Options: opts}).pollInterval() != 45*time.Second {
		t.Fatalf("notification interval was not retained: %v", err)
	}
	opts.WatchCI = 0
	opts.RefreshInterval = -time.Second
	if err := opts.validateCI(); err == nil {
		t.Fatal("negative refresh interval was accepted")
	}
}

func TestRefreshKeepsPRRunAndJobAcrossReordering(t *testing.T) {
	unit := review.Check{Name: "unit", RunID: 10, JobID: 101, State: review.Failing}
	build := review.Check{Name: "build", RunID: 10, JobID: 102, State: review.Failing}
	lint := review.Check{Name: "lint", RunID: 20, JobID: 201, State: review.Passing}
	old := review.PR{Number: 1, Checks: []review.Check{unit, build, lint}}
	other := review.PR{Number: 2, Checks: []review.Check{unit}}
	view := review.DefaultView()
	view.Source = "github"
	key := pageKey{tab: checksTab, pr: old.Number, run: 10}
	a := app{Options: Options{View: view}, prs: []review.PR{old, other}, selected: old.Number,
		tab: checksTab, detailFocus: true, pages: map[pageKey]pageData{}}
	fresh := old
	fresh.UpdatedAt = time.Now()
	fresh.Checks = []review.Check{lint, build, unit}
	if a.applyRefresh(fetchResult{prs: []review.PR{other, fresh}, automatic: true}, key) {
		t.Fatal("an unchanged run's request was canceled on reorder")
	}
	run, _, _ := a.currentWorkflow()
	a.openJobLog()
	if a.selected != old.Number || run.RunID != 10 || a.jobLog == nil || a.jobLog.target().Check.JobID != 101 {
		t.Fatalf("refresh changed the selection: PR %d, run %d, log %+v", a.selected, run.RunID, a.jobLog)
	}
	a.handleJobLogKey(27)
	fresh.Checks = []review.Check{lint, build}
	a.applyRefresh(fetchResult{prs: []review.PR{other, fresh}, automatic: true}, pageKey{})
	a.openJobLog()
	if !a.checkChoiceLost() || a.jobLog != nil {
		t.Fatal("a missing job silently switched the log target")
	}
	a.moveCheckJob('}')
	a.openJobLog()
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 102 {
		t.Fatal("explicit job selection did not recover")
	}
}

func TestRefreshKeepsReadingPRWhenItLeavesTheFilter(t *testing.T) {
	failing := review.Check{State: review.Failing}
	old := review.PR{Number: 1, Checks: []review.Check{failing}}
	other := review.PR{Number: 2, Checks: []review.Check{failing}}
	a := app{Options: Options{View: review.DefaultView()}, prs: []review.PR{old, other},
		selected: old.Number, detailFocus: true}
	fresh := review.PR{Number: old.Number, Checks: []review.Check{{State: review.Passing}}}
	a.applyRefresh(fetchResult{prs: []review.PR{other, fresh}, automatic: true}, pageKey{})
	if a.selected != old.Number || len(a.visible()) != 1 {
		t.Fatal("filter changed the PR being read or included it in the list")
	}
	a.focusList()
	if a.selected != other.Number {
		t.Fatal("returning to the list did not restore the filter")
	}
}
