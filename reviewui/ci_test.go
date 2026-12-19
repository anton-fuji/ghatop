package reviewui

import (
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestWatchCIRequiresAnExplicitGitHubDestination(t *testing.T) {
	github := review.View{Source: "github"}
	for _, options := range []Options{
		{View: github, WatchCI: 30 * time.Second},
		{View: github, Agent: "reviewer", WatchCI: 2 * time.Second},
		{View: review.DefaultView(), Agent: "reviewer"},
	} {
		if err := options.validateCI(); err == nil {
			t.Fatalf("invalid configuration accepted: %+v", options)
		}
	}
	if err := (Options{View: github, Agent: "reviewer", WatchCI: 30 * time.Second}).validateCI(); err != nil {
		t.Fatal(err)
	}
}

func TestAutomaticRefreshPreservesUnchangedPage(t *testing.T) {
	pr := review.PR{Number: 2, Checks: []review.Check{{RunID: 10, State: review.Pending}}}
	key := pageKey{tab: checksTab, pr: 2, run: 10}
	a := app{prs: []review.PR{pr}, pages: map[pageKey]pageData{key: {}}}
	if a.invalidateChangedPages([]review.PR{pr}, key) || len(a.pages) != 1 {
		t.Fatal("unchanged refresh invalidated active page")
	}
	pr.Checks = []review.Check{{RunID: 10, State: review.Failing}}
	if !a.invalidateChangedPages([]review.PR{pr}, key) || len(a.pages) != 0 {
		t.Fatal("changed check did not invalidate the active page")
	}
}

func TestCIRefreshKeepsSelectedRunAcrossReordering(t *testing.T) {
	first := review.Check{Name: "old failure", Workflow: "Test", State: review.Failing, RunID: 10}
	second := review.Check{Name: "new failure", Workflow: "Build", State: review.Failing, RunID: 20}
	a := app{selected: 7, detailFocus: true, tab: checksTab,
		prs: []review.PR{{Number: 7, Checks: []review.Check{first, second}}}}
	a.cycleWorkflow(']')
	old, _, _ := a.currentWorkflow()
	a.prs[0].Checks = []review.Check{second, first}
	a.retainWorkflow(old)
	failures := a.selectedFailures()
	if len(failures) != 1 || failures[0].Check.RunID != 20 {
		t.Fatalf("refresh changed the manually selected workflow: %+v", failures)
	}
}
