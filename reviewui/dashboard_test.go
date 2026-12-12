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
