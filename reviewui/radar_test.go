package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestRadarSignals(t *testing.T) {
	check := func(name, outcome string) review.Check { return review.Check{Name: name, Outcome: outcome} }
	runs := []review.HistoryRun{
		{HeadSHA: "a", Jobs: []review.Check{check("retry", "success"), check("sha", "failure"), check("changed", "success"), check("few", "success")}},
		{HeadSHA: "b", Jobs: []review.Check{check("retry", "failure"), check("sha", "skipped"), check("changed", "timed_out")}},
		{HeadSHA: "a", Jobs: []review.Check{check("retry", "success"), check("sha", "success"), check("changed", "success"), check("few", "cancelled")}, PreviousJobs: []review.Check{check("retry", "failure"), check("sha", "skipped"), check("changed", "failure"), check("changed", "failure")}},
	}
	rows := radarRows(historyTrends(runs), runs)
	if len(rows) != 4 || rows[0].name != "retry" || rows[0].retry != "×→✓" || rows[0].changes != 2 || rows[0].passed != 2 || rows[0].failed != 1 || rows[0].sameSHA {
		t.Fatalf("rerun leaked into trend: %+v", rows)
	}
	if rows[1].name != "sha" || !rows[1].sameSHA || rows[1].retry != "" || rows[1].changes != 1 {
		t.Fatalf("same SHA: %+v", rows[1])
	}
	if rows[2].name != "changed" || rows[2].priority() != 1 {
		t.Fatalf("ambiguous retry: %+v", rows[2])
	}
	a := demoDashboard(t, "en", 120, 28)
	if s, _ := a.radarSignal(rows[3]); s != "Too few" {
		t.Fatalf("few: %+v", rows[3])
	}
	for i := range runs {
		runs[i].HeadSHA = ""
	}
	for _, row := range radarRows(historyTrends(runs), runs) {
		if row.sameSHA {
			t.Fatal("missing SHA treated as equal")
		}
	}
}

func TestRadarNavigation(t *testing.T) {
	for _, lang := range []string{"en", "ja"} {
		for _, size := range [][2]int{{120, 28}, {84, 20}, {32, 12}, {24, 12}, {22, 9}} {
			a := demoDashboard(t, lang, size[0], size[1])
			a.pages = make(map[pageKey]pageData)
			press := func(keys string) {
				for _, key := range keys {
					a.handleKey(t.Context(), key, nil, nil, nil)
				}
			}
			press("ga")
			key, load := a.pageRequest()
			if !a.radar || load == nil || key.tab != historyTab {
				t.Fatal("missing radar")
			}
			a.pages[key] = load(t.Context())
			text := dashboardText(t, a)
			if !strings.Contains(text, "63%") || a.height >= 12 && !strings.Contains(text, "×→✓") {
				t.Fatal(text)
			}
			press("G")
			a.frame()
			if a.width == 32 && a.historyTop == 0 {
				t.Fatal("missing scroll")
			}
			press("gh")
			other, _ := a.pageRequest()
			if other == key || a.radar || a.historyTop != 0 {
				t.Fatal("radar shares cache or scroll position with history")
			}
			press(":radar\r")
			if !a.radar || a.checkView != historyPane {
				t.Fatal("palette")
			}
			press("\x1b")
			if a.checkView != summaryPane {
				t.Fatal("exit")
			}
		}
	}
}
