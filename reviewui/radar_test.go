package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/citrends"
)

func TestRadarSignalTooFew(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	row := citrends.RadarRow{Trend: citrends.Trend{Passed: 1}}
	if s, _ := a.radarSignal(row); s != "Too few" {
		t.Fatal(s)
	}
}

func TestRadarNavigation(t *testing.T) {
	for _, lang := range []string{"en", "ja"} {
		for _, size := range [][2]int{{120, 28}, {84, 20}, {32, 12}, {24, 12}, {22, 9}} {
			a := demoDashboard(t, lang, size[0], size[1])
			a.pages = make(map[pageKey]pageData)
			press := func(keys string) {
				for _, key := range keys {
					a.handleKey(t.Context(), key, nil, nil)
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
