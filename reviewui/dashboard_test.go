package reviewui

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func dashboardText(t *testing.T, a *app) string {
	t.Helper()
	var out strings.Builder
	if err := screen.NewRenderer(&out).Draw(a.frame()); err != nil {
		t.Fatal(err)
	}
	return regexp.MustCompile("\x1b\\[[0-9;]*m").ReplaceAllString(out.String(), "")
}

func TestDashboardUsesFilteredCountAndRestoresSelection(t *testing.T) {
	a := app{width: 84, height: 20, Options: Options{View: review.DefaultView()}, selected: 2}
	for i := 1; i <= 5; i++ {
		pr := review.PR{Number: i, Title: "選択中のタイトル", Checks: []review.Check{{Name: "compile", State: review.Passing}}}
		if i <= 3 {
			pr.Checks = append(pr.Checks, review.Check{Name: "integration", State: review.Failing})
		}
		a.prs = append(a.prs, pr)
	}
	original := dashboardText(t, &a)
	if strings.Count(original, "╰─ integration") != 3 || strings.Count(original, "╭") != 2 {
		t.Fatal(original)
	}
	if strings.Index(original, "× integration") > strings.Index(original, "✓ compile") || a.prs[1].Checks[0].Name != "compile" {
		t.Fatal("overview must prioritize failure without reordering source checks")
	}
	a.helpOpen = true
	if popup := dashboardText(t, &a); !strings.Contains(popup, "╭─ #2  選択中のタイトル") {
		t.Fatal(popup)
	}
	a.helpOpen = false
	if dashboardText(t, &a) != original {
		t.Fatal("closing help changed the dashboard")
	}
	a.View.Filter = review.All
	if page, stride := a.listLayout(len(a.visible())); page < 5 || stride != 2 {
		t.Fatalf("full list page=%d stride=%d", page, stride)
	}
	a.width = 32
	if narrow := dashboardText(t, &a); strings.Contains(narrow, "╭") || strings.Contains(narrow, "╰─") {
		t.Fatal(narrow)
	}
}

func TestDashboardChangeMeterAndFailureOverflow(t *testing.T) {
	a := app{width: 120, height: 28, Options: Options{View: review.DefaultView()}, selected: 1}
	a.prs = []review.PR{{Number: 1, Title: "Title", HasDiffStats: true, ChangedFiles: 2, Added: 100, Deleted: 1, Checks: []review.Check{
		{Name: strings.Repeat("長", 50) + "linux", State: review.Failing},
		{Name: "windows", State: review.Failing},
	}}}
	got := dashboardText(t, &a)
	for _, want := range []string{"linux +1", "+100  −1  ━━━━━━━─", "×2"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestDashboardDistinguishesPRsFromChecks(t *testing.T) {
	a := mouseApp()
	a.prs = append(a.prs, review.PR{Number: 5, Checks: []review.Check{
		{State: review.Passing}, {State: review.Passing, Outcome: "SKIPPED"},
	}})
	a.height = 34
	got := dashboardText(t, a)
	for _, want := range []string{"PR CI", "× 4  ○ 0  ✓ 1", "All PR checks  14", "− skipped", "NORMAL", "#1  × failed"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q: %s", want, got)
		}
	}
	if s := a.checkSummary(a.prs[4].Checks); s != "1 passed  /  1 skipped" {
		t.Fatal(s)
	}
	a.height = 20
	if got := dashboardText(t, a); strings.Contains(got, "All PR checks") || !strings.Contains(got, "#4") {
		t.Fatal(got)
	}
}

func TestModePreservesShortcutsAndBranch(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.prs[0].Head = "test-branch"
	a.prs[0].Base = "main"
	a.openTab(checksTab)
	for _, locale := range []string{"en", "ja"} {
		a.View.Locale = locale
		for _, w := range []int{120, 84, 32} {
			a.width = w
			got := dashboardText(t, a)
			for _, want := range []string{"CHECKS", "Enter", "[ ]", "?"} {
				if !strings.Contains(got, want) {
					t.Fatalf("missing %q: %s", want, got)
				}
			}
			if w >= 84 && strings.Count(got, "test-branch → main") != 1 {
				t.Fatal(got)
			}
			a.openPrompt(commandPrompt, "")
			if popup := dashboardText(t, a); !strings.Contains(popup, "COMMAND") {
				t.Fatal(popup)
			}
			a.prompt = noPrompt
		}
	}
}

func TestOverviewActionTargets(t *testing.T) {
	for _, tc := range []struct {
		key  rune
		pane checkPane
	}{{'4', summaryPane}, {toggleGraph, graphPane}, {toggleReplay, replayPane}} {
		a := mouseApp()
		clicked := false
		for _, target := range a.mouse.targets {
			if target.key == tc.key && target.area.Min.Y > 6 && target.area.Min.Y < a.height-3 {
				clickAt(t, a, target.area.Min, 100)
				clicked = true
				break
			}
		}
		if !clicked || !a.detailFocus || a.tab != checksTab || a.checkView != tc.pane || a.selected != 1 {
			t.Fatalf("action %d did not open requested pane", tc.key)
		}
	}
}

func TestInlineMapFitsAndTargetsSelectedRun(t *testing.T) {
	a := mouseApp()
	checks := a.prs[0].Checks
	a.prs[0].Workflows = []review.Workflow{{Name: "CI", HasGraph: true, Jobs: []review.Job{
		{ID: "build", Name: "build", State: review.Passing},
		{ID: "test", Name: "test", Needs: []string{"build"}, State: review.Failing, Checks: checks[:1]},
		{ID: "lint", Name: "lint", Needs: []string{"build"}, State: review.Failing, Checks: checks[1:2]},
	}}}
	a.openTab(checksTab)
	a.graphTop = 7
	got := dashboardText(t, a)
	if !strings.Contains(got, "gw Expand") || !strings.Contains(got, "Stage 2") || a.graphTop != 7 {
		t.Fatal(got)
	}
	for _, target := range a.mouse.targets {
		if target.job == "lint" && target.area.Dy() == 3 {
			clickAt(t, a, target.area.Min, 100)
			clickAt(t, a, target.area.Min, 230)
			break
		}
	}
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 2 {
		t.Fatal("inline graph selected wrong log")
	}
	a.handleJobLogKey(27)
	a.height = 15
	if got := dashboardText(t, a); strings.Contains(got, "gw Expand") || !strings.Contains(got, "lint") {
		t.Fatal(got)
	}
}

func TestDashboardCountsAndAllPassing(t *testing.T) {
	a := mouseApp()
	if got := dashboardText(t, a); !strings.Contains(got, "×2 ✓1") {
		t.Fatal(got)
	}
	a.lastRefresh = time.Now()
	for i := range a.prs {
		a.prs[i].Checks = a.prs[i].Checks[2:]
	}
	if got := dashboardText(t, a); !strings.Contains(got, "○─●") || !strings.Contains(got, "No failed checks") {
		t.Fatal(got)
	}
	a.prs[0].Checks[0].State = review.Pending
	if strings.Contains(dashboardText(t, a), "○─●") {
		t.Fatal("pending job displayed as all passing")
	}
}
