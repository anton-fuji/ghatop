package reviewui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestZoomRestoresViewport(t *testing.T) {
	for _, size := range [][2]int{{120, 28}, {84, 20}, {32, 12}} {
		for _, keys := range []string{"j", "1G", "2G", "3G", "4G", "gwG", "ghG", "gr", "4\rG"} {
			t.Run(fmt.Sprintf("%dx%d/%q", size[0], size[1], keys), func(t *testing.T) {
				a := demoDashboard(t, "ja", size[0], size[1])
				a.pages = map[pageKey]pageData{}
				a.mouse.preferred = 42
				press := func(keys string) {
					for _, k := range keys {
						a.handleKey(t.Context(), k, nil, nil)
						if key, load := a.pageRequest(); load != nil {
							if _, cached := a.pages[key]; !cached {
								a.pages[key] = load(t.Context())
							}
						}
						a.frame()
					}
				}
				press(keys)
				before := dashboardText(t, a)
				press("z")
				if !a.zoom.active || a.mouse.divider != 0 || dashboardText(t, a) == before {
					t.Fatal("pane did not expand")
				}
				if a.zoomList() {
					if _, load := a.pageRequest(); load != nil {
						t.Fatal("hidden preview requested")
					}
				}
				press(":zoom\r")
				if a.zoom.active || a.mouse.preferred != 42 || dashboardText(t, a) != before {
					t.Fatalf("viewport changed after zoom\n%s\n%s", before, dashboardText(t, a))
				}
			})
		}
	}
}

func TestZoomClickAndSearch(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.frame()
	for _, target := range a.mouse.targets {
		if target.key == 'z' {
			clickAt(t, a, target.area.Min, 0)
			break
		}
	}
	if !a.zoomList() {
		t.Fatal("zoom shortcut not clickable")
	}
	for _, k := range "/z" {
		a.handleKey(t.Context(), k, nil, nil)
	}
	if !a.zoom.active {
		t.Fatal("search toggled zoom")
	}
	for _, k := range "\x1b:reset\r" {
		a.handleKey(t.Context(), k, nil, nil)
	}
	if a.zoom.active {
		t.Fatal("reset left zoom on")
	}
}

func TestSyncRequiresSuccessfulPolling(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.View.Source = "github"
	a.View.Repo = "team/repo"
	a.RefreshInterval = 30 * time.Second
	synced := func() bool { return strings.Contains(dashboardText(t, a), "SYNC") }
	if synced() {
		t.Fatal("sync before initial refresh")
	}
	a.lastRefresh = time.Now()
	if !synced() {
		t.Fatal("missing sync indicator")
	}
	a.refreshFailed = true
	if synced() {
		t.Fatal("sync after failed refresh")
	}
}

func TestZoomShortcutAtSplitWidth(t *testing.T) {
	for _, lang := range []string{"ja", "en"} {
		a := demoDashboard(t, lang, 84, 20)
		for i := range 2 {
			a.frame()
			for _, target := range a.mouse.targets {
				if target.key == 'z' {
					clickAt(t, a, target.area.Min, 500*i)
					break
				}
			}
			if a.zoomList() != (i == 0) {
				t.Fatalf("%s: missing zoom shortcut on click %d", lang, i+1)
			}
		}
	}
}

func TestLogZoomRestoresParent(t *testing.T) {
	for _, initial := range []bool{false, true} {
		a := demoDashboard(t, "en", 120, 28)
		if initial {
			a.toggleZoom()
		}
		initialZoom := a.zoom
		a.openRunLog(review.Check{RunID: 10, JobID: 20})
		if a.zoom.active {
			t.Fatal("Actions log inherited PR zoom")
		}
		a.toggleZoom()
		a.handleJobLogKey('h')
		if a.zoom != initialZoom || !a.runs.open {
			t.Fatal("Actions log leaked zoom to PRs")
		}
		a.runs.open = false
		if initial {
			a.toggleZoom()
		}
		detailPress(t, a, "4")
		if initial {
			a.toggleZoom()
		}
		a.frame()
		parent := a.zoom
		detailPress(t, a, "\rzgd")
		if a.zoom.active || a.jobLog.original == nil {
			t.Fatal("comparison inherited zoom")
		}
		detailPress(t, a, "h")
		if !a.zoom.active {
			t.Fatal("comparison did not restore zoomed log")
		}
		detailPress(t, a, "h")
		if a.zoom != parent || a.jobLog != nil {
			t.Fatal("log did not restore checks")
		}
	}
}
