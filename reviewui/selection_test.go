package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestRefreshRequiresExplicitPRSelectionBeforeSharing(t *testing.T) {
	for _, auto := range []bool{false, true} {
		for _, key := range []rune{'\r', 'l', '\t', '4', 'j'} {
			a := mouseApp()
			a.Agent = "auto"
			// The old PR is still open but no longer matches the failure filter.
			next := append([]review.PR(nil), a.prs...)
			next[0].Checks = []review.Check{{State: review.Passing}}
			refreshed := fetchResult{automatic: auto, prs: next}
			a.applyRefresh(refreshed, pageKey{})
			a.applyRefresh(refreshed, pageKey{})
			if a.selected != 2 || !a.prReplaced || len(a.selectedFailures()) != 0 {
				t.Fatal("replacement PR was eligible for sharing")
			}
			for _, keys := range []string{" c", ":ci-send\r"} {
				for _, k := range keys {
					a.handleKey(t.Context(), k, nil, nil, nil)
				}
				if a.ciStatus != (message{}) {
					t.Fatal("attempted to resolve agent for replacement PR")
				}
			}
			for _, locale := range []string{"ja", "en"} {
				a.View.Locale = locale
				for _, width := range []int{22, 32, 120} {
					hint := a.footerStatus(width)
					if !strings.Contains(hint, "Enter") || screen.TextWidth(hint) > width-4 {
						t.Fatalf("missing selection hint: %q at width %d", hint, width)
					}
				}
			}
			a.handleNavigation(key)
			failures := a.selectedFailures()
			if a.prReplaced || len(failures) != 2 || failures[0].PRNumber != a.selected {
				t.Fatalf("selection with %q not acknowledged: %v", key, failures)
			}
		}
	}
}

func TestRefreshGuardsPRThroughEmptyListAndMouseSelection(t *testing.T) {
	a := mouseApp()
	a.applyRefresh(fetchResult{automatic: true}, pageKey{})
	a.handleNavigation('\r')
	a.applyRefresh(fetchResult{automatic: true, prs: mouseApp().prs[1:]}, pageKey{})
	a.frame()
	if !a.prReplaced || a.detailFocus || len(a.selectedFailures()) > 0 {
		t.Fatal("selection guard was lost through empty list")
	}
	for _, target := range a.mouse.targets {
		if target.pr == a.selected {
			clickAt(t, a, target.area.Min, 100)
			if a.prReplaced || len(a.selectedFailures()) != 2 {
				t.Fatal("row click did not select the replacement")
			}
			return
		}
	}
	t.Fatal("no list target")
}

func TestDeferredPRReplacement(t *testing.T) {
	for _, mode := range []string{"detail", "title", "log", "removed log"} {
		t.Run(mode, func(t *testing.T) {
			a := mouseApp()
			a.pages = make(map[pageKey]pageData)
			switch mode {
			case "detail":
				a.openTab(checksTab)
			case "title":
				a.titleOpen = true
			default:
				a.openOverviewLog("1:job:1")
				a.pages[a.jobLog.key()] = pageData{}
			}
			next := append([]review.PR(nil), a.prs...)
			next[0].Checks = []review.Check{{State: review.Passing}}
			if mode == "removed log" {
				next = next[1:]
			}
			a.applyRefresh(fetchResult{automatic: true, prs: next}, pageKey{})
			if mode == "removed log" {
				if a.jobLog == nil || len(a.selectedFailures()) != 0 {
					t.Fatal("detached log could be shared")
				}
			} else if a.selected != 1 || a.prReplaced {
				t.Fatal("interrupted the active PR")
			}
			a.handleKey(t.Context(), 27, nil, nil, nil)
			if a.detailFocus || a.selected != 2 || !a.prReplaced || len(a.selectedFailures()) != 0 {
				t.Fatal("returning to list implicitly selected another PR for sharing")
			}
		})
	}
}

func TestListSharesWholePRRegardlessOfPreview(t *testing.T) {
	for _, width := range []int{32, 120} {
		a := mouseApp()
		a.width = width
		a.prs[0].Checks[1].RunID = 12
		a.openTab(checksTab)
		if got := a.selectedFailures(); len(got) != 1 || got[0].Check.RunID != 11 {
			t.Fatal(got)
		}
		a.handleNavigation('h')
		for _, lost := range []bool{false, true} {
			a.runReplaced = lost
			got := a.selectedFailures()
			if len(got) != 2 || got[0].PRNumber != 1 || got[1].PRNumber != 1 {
				t.Fatal(got)
			}
		}
	}
}

func TestNoDetailWhenNoResults(t *testing.T) {
	a := mouseApp()
	for _, k := range "/nobody\r" {
		a.handleKey(t.Context(), k, nil, nil, nil)
	}
	for _, key := range []rune{'l', term.Right, '\r', '\n', '\t', '1', '2', '3', '4', nextPageTab, previousPageTab, toggleGraph, toggleReplay, toggleBooth, 'K'} {
		a.handleViewKey(key, nil)
		if a.selected != 0 || a.detailFocus || a.jobLog != nil || a.titleOpen {
			t.Fatalf("opened empty details via %d", key)
		}
	}
	a.handleNavigation(27)
	a.handleNavigation('4')
	if a.selected != 1 || !a.detailFocus {
		t.Fatal("could not return to matching PRs")
	}
	a.handleViewKey('f', nil)
	a.handleViewKey('f', nil)
	if a.detailFocus || a.selected != 0 {
		t.Fatal("empty filter left detail focused")
	}
}
