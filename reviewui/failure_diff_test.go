package reviewui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestTriageRoundTrip(t *testing.T) {
	for _, lang := range []string{"en", "ja"} {
		for _, size := range [][2]int{{32, 12}, {84, 20}, {120, 28}} {
			t.Run(fmt.Sprintf("%s-%d", lang, size[0]), func(t *testing.T) {
				a := demoDashboard(t, lang, size[0], size[1])
				a.pages = make(map[pageKey]pageData)
				press := func(keys string) string {
					t.Helper()
					for _, k := range keys {
						a.handleKey(t.Context(), k, nil, nil, nil)
						if key, load := a.pageRequest(); load != nil {
							if _, ok := a.pages[key]; !ok {
								data := load(t.Context())
								if data.err != nil {
									t.Fatal(data.err)
								}
								a.pages[key] = data
							}
						}
						a.frame()
					}
					return dashboardText(t, a)
				}
				if text := press("4\rgf"); !strings.Contains(text, "filters_test.go:24") || a.editor != nil {
					t.Fatal(text)
				}
				press("/TestListFilters\r")
				orig := a.jobLog
				match, top := orig.match, orig.top
				text := press("gd")
				if !strings.Contains(text, "✓ 7 → × 8") || !strings.Contains(text, "filters_test.go") {
					t.Fatal(text)
				}
				if orig == a.jobLog || orig.key() == a.jobLog.key() {
					t.Fatal("log view was overwritten")
				}
				press("/exit code\rnN")
				if a.jobLog.match < 0 {
					t.Fatal("search failed")
				}
				press("\x1b")
				if a.jobLog != orig || orig.match != match || orig.top != top {
					t.Fatal("lost the original position")
				}
				press(":failure-diff\rgd\x1b")
				if a.jobLog != nil {
					t.Fatal("unexpected log on return")
				}
				text = press(":radar\r")
				if !strings.Contains(text, "×→✓") || !a.radar || (size[0] == 32 && !strings.Contains(text, a.tr("→新", "→new"))) {
					t.Fatal(text)
				}
				if text = press("gh"); a.radar || !strings.Contains(text, "00:37") {
					t.Fatal(text)
				}
				press("ga]\x1b")
				if a.checkView != summaryPane || a.workflowIndex != 1 {
					t.Fatal("radar workflow selection lost")
				}
			})
		}
	}
}

func TestDiffReportKeepsOriginalJob(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.pages = make(map[pageKey]pageData)
	a.openTab(checksTab)
	a.openJobLog()
	raw := a.jobLog
	raw.targets[0].Check.JobID = 51
	raw.targets[0].Check.RunID = 5
	a.pages[raw.key()] = pageData{log: review.JobLog{FailedStep: "Test", Lines: []string{"failure"}}}
	a.toggleFailureDiff()
	key := a.jobLog.key()
	if len(a.selectedFailures()) != 0 {
		t.Fatal("sent while loading")
	}
	a.pages[key] = pageData{err: errors.New("no match")}
	if len(a.selectedFailures()) != 0 {
		t.Fatal("sent on comparison error")
	}
	a.handleJobLogKey('r')
	if _, ok := a.pages[key]; ok {
		t.Fatal("retry did not evict failed comparison")
	}
	a.pages[key] = pageData{log: review.JobLog{FailedStep: "✓ 4 → × 5", BaselineRunID: 4, BaselineJobID: 41, Lines: []string{"+ failure"}}}
	a.applyRefresh(fetchResult{prs: a.prs}, pageKey{})
	got := a.selectedFailures()
	if len(got) != 1 || got[0].FailedStep != "Test" || got[0].Check.JobID != 51 || got[0].BaselineJobID != 41 || got[0].BaselineRunID != 4 {
		t.Fatal(got)
	}
	a.handleJobLogKey(27)
	if a.jobLog != raw || a.selectedFailures()[0].BaselineRunID != 0 {
		t.Fatal("baseline leaked to raw log")
	}
}
