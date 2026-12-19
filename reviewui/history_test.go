package reviewui

import (
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/citrends"
	"github.com/anton-fuji/ghatop/review"
)

func TestDurationSummary(t *testing.T) {
	runs := make([]review.HistoryRun, 8)
	runs[6].Duration = 10 * time.Second
	runs[7].Duration = 8 * time.Second
	if got := durationSummary(runs); !strings.HasSuffix(got, "00:08  -20%") {
		t.Fatal(got)
	}
}

func TestHistoryPaneNavigation(t *testing.T) {
	for _, locale := range []string{"en", "ja"} {
		for _, size := range [][2]int{{120, 28}, {84, 20}, {32, 12}, {24, 12}, {22, 9}} {
			a := demoDashboard(t, locale, size[0], size[1])
			a.pages = make(map[pageKey]pageData)
			press := func(s string) {
				for _, k := range s {
					a.handleKey(t.Context(), k, nil, nil)
				}
			}
			press("gh")
			key, load := a.pageRequest()
			if load == nil || key.tab != historyTab || a.canOpenJobLog() {
				t.Fatal("wrong page")
			}
			a.pages[key] = load(t.Context())
			text := dashboardText(t, a)
			if !strings.Contains(text, "63%") || a.height > 9 && !strings.Contains(text, "✓") {
				t.Fatal(text)
			}
			if a.width >= 32 && !strings.Contains(text, "integration") {
				t.Fatal(text)
			}
			if a.width == 32 && !strings.Contains(text, a.tr("→新", "→new")) {
				t.Fatal(text)
			}
			press("G")
			a.frame()
			if a.width == 32 && a.historyTop == 0 {
				t.Fatal("history did not scroll")
			}
			press("]")
			other, _ := a.pageRequest()
			if key == other || a.historyTop != 0 {
				t.Fatal("wrong run cache key or scroll offset")
			}
			press("[\x1b")
			if a.checkView != summaryPane || !a.detailFocus {
				t.Fatal("did not return to checks")
			}
			press(":history\r")
			if a.checkView != historyPane {
				t.Fatal("missing palette action")
			}
			press("h")
			if k, _ := a.pageRequest(); k.tab == historyTab {
				t.Fatal("list loads history")
			}
		}
	}
}

func TestFailureFirstPreservesManualRun(t *testing.T) {
	a := mouseApp()
	a.prs[0].Checks = []review.Check{
		{Name: "build", RunID: 10, JobID: 1, State: review.Passing},
		{Name: "tests", RunID: 20, JobID: 2, State: review.Failing},
	}
	a.openTab(checksTab)
	if run, i, _ := a.currentWorkflow(); run.RunID != 20 || i != 1 {
		t.Fatal(run)
	}
	a.cycleWorkflow('[')
	a.openTab(overviewTab)
	a.showChecks(graphPane)
	if run, _, _ := a.currentWorkflow(); run.RunID != 10 {
		t.Fatal("lost manual selection")
	}
	next := append([]review.PR(nil), a.prs...)
	c := next[0].Checks
	next[0].Checks = []review.Check{c[1], c[0]}
	a.applyRefresh(fetchResult{prs: next, automatic: true}, pageKey{})
	if run, _, _ := a.currentWorkflow(); run.RunID != 10 {
		t.Fatal("lost selection on refresh")
	}
}

func TestDurationGraphAndJobColumns(t *testing.T) {
	for _, width := range []int{84, 120} {
		h, pitch := 20, 5
		if width == 120 {
			h, pitch = 28, 6
		}
		a := demoDashboard(t, "en", width, h)
		a.showChecks(historyPane)
		key, load := a.pageRequest()
		a.pages = map[pageKey]pageData{key: load(t.Context())}
		text := dashboardText(t, a)
		bar := strings.Repeat("█", pitch-1)
		if strings.Count(text, bar) < 3 || !strings.Contains(text, "00:37  +19%") || !strings.Contains(text, "publish report") {
			t.Fatal(text)
		}
		if width == 120 && (!strings.Contains(text, "First 4 → Last 4") || !strings.Contains(text, "75%   →   50%")) {
			t.Fatal(text)
		}
		if width == 120 && !strings.Contains(text, "Duration by run") {
			t.Fatal("run breakdown displaced")
		}
		lines := strings.Split(text, "\x1b[")
		col := func(line, mark string) int {
			_, s, _ := strings.Cut(line, "H")
			return len([]rune(s[:strings.LastIndex(s, mark)]))
		}
		latest, failed := -1, -1
		for _, line := range lines {
			if strings.Contains(line, bar) {
				latest = col(line, bar) + (pitch-2)/2
			}
			if strings.Contains(line, "test / integration") {
				failed = col(line, "×")
			}
		}
		if latest < 0 || latest != failed {
			t.Fatalf("latest bar at %d, job at %d", latest, failed)
		}
	}
}

func TestHistoryHalfRatesAndLayout(t *testing.T) {
	for _, tc := range []struct {
		results []citrends.Result
		want    string
	}{
		{[]citrends.Result{citrends.Passed, citrends.Failed, citrends.Passed, citrends.Passed}, " 75%"},
		{[]citrends.Result{citrends.Passed, citrends.Excluded, citrends.Duplicate, citrends.Absent}, "100%"},
		{[]citrends.Result{citrends.Excluded, citrends.Failed, citrends.Absent, citrends.Failed}, "  0%"},
		{[]citrends.Result{citrends.Absent, citrends.Excluded, citrends.Duplicate}, "   —"},
	} {
		if got := passRate(citrends.Count(tc.results)); got != tc.want {
			t.Fatalf("%v: got %q, want %q", tc.results, got, tc.want)
		}
	}
	for width := 54; width <= 180; width++ {
		for n := 1; n <= 8; n++ {
			col := wideHistoryColumns(4, width, n, []citrends.Trend{{Name: "integration"}})
			if col.rateX > 29 || col.barX+col.pitch*n > 4+width || col.barX < col.rateX+12 ||
				col.halvesX != 0 && (n < 4 || col.halvesX < col.rateX+12 || col.halvesX+16 > col.barX) {
				t.Fatalf("invalid layout at width %d for %d runs: %+v", width, n, col)
			}
		}
	}
}
