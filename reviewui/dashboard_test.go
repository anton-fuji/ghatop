package reviewui

import (
	"regexp"
	"strings"
	"testing"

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
	for _, want := range []string{"linux +1", "+100  −1  ━━━━━━━─", "××"} {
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
	for _, want := range []string{"PR CI", "×4  ○0  ✓1", "All PR checks  14", "− skipped", "NORMAL", "#1  × failed"} {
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
	a := mouseApp()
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
