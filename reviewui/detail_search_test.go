package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func detailPress(t *testing.T, a *app, keys string) string {
	t.Helper()
	for _, key := range keys {
		if a.handleKey(t.Context(), key, nil, nil) {
			t.Fatalf("%q exited", keys)
		}
		if k, load := a.pageRequest(); load != nil {
			if a.pages == nil {
				a.pages = map[pageKey]pageData{}
			}
			if _, ok := a.pages[k]; !ok {
				a.pages[k] = load(t.Context())
			}
		}
		a.frame()
	}
	return dashboardText(t, a)
}

func TestSearchCurrentDetail(t *testing.T) {
	for _, size := range [][2]int{{32, 12}, {120, 28}} {
		for _, locale := range []string{"ja", "en"} {
			a := demoDashboard(t, locale, size[0], size[1])
			text := detailPress(t, a, "/#128\r3/filters\r")
			if !a.detailFocus || a.tab != filesTab || a.selected != 128 || a.query != "#128" || !a.local.onRow(-1) || !strings.Contains(text, "1/1") {
				t.Fatal(text)
			}
			text = detailPress(t, a, ":find\rRETURN\r")
			if len(a.local.hits) != 3 || !a.local.onRow(a.local.hits[0].row) || !strings.Contains(text, "1/3") {
				t.Fatal(text)
			}
			text = detailPress(t, a, "N")
			if a.local.index != 2 || !strings.Contains(text, "3/3") {
				t.Fatal(text)
			}
			text = detailPress(t, a, "n/cancel\x1b")
			if a.local.index != 0 || a.local.query != "return" {
				t.Fatal(text)
			}
			detailPress(t, a, ":noh\r")
			if a.local.query != "" || a.query != "#128" || !a.detailFocus {
				t.Fatal("clearing local search affected global filter")
			}
			text = detailPress(t, a, "/not-in-patch\r")
			if !strings.Contains(text, a.tr("一致なし", "No matches")) || !a.detailFocus {
				t.Fatal(text)
			}
			detailPress(t, a, "]")
			if a.local.query != "" || a.fileIndex != 1 {
				t.Fatal("file change leaked search")
			}
			text = detailPress(t, a, "2/long title\r")
			if a.tab != conversationTab || len(a.local.hits) != 1 || a.local.hits[0].row < a.talkTop || !strings.Contains(text, "1/1") {
				t.Fatal(text)
			}
			text = detailPress(t, a, "h")
			if a.local.query != "" || a.query != "#128" || a.detailFocus {
				t.Fatal(text)
			}
		}
	}
}

func TestSearchAcrossSoftWrap(t *testing.T) {
	a := demoDashboard(t, "ja", 32, 12)
	a.pages = map[pageKey]pageData{{tab: filesTab, pr: a.selected}: {files: []review.ChangedFile{{Filename: "x", Patch: "@@ -0,0 +1 @@\n+" + strings.Repeat("a", 80) + "注文一覧" + "\n+" + strings.Repeat("x", 100)}}}}
	text := detailPress(t, a, "3/注文一覧\r")
	if len(a.local.hits) != 1 || a.fileTop == 0 || !strings.Contains(text, "注文") {
		t.Fatal(text)
	}
	detailPress(t, a, "gg")
	if a.fileTop != 0 {
		t.Fatal("redraw undid manual scrolling")
	}
	text = detailPress(t, a, "n")
	if a.fileTop == 0 {
		t.Fatal(text)
	}
	a.width = 120
	text = dashboardText(t, a)
	if !strings.Contains(text, "注文") {
		t.Fatal(text)
	}
}

func TestSearchCheckJobTargets(t *testing.T) {
	for _, size := range [][2]int{{32, 12}, {120, 28}} {
		for _, view := range []string{"4", "gw", "gh", "ga", "gr"} {
			a := demoDashboard(t, "en", size[0], size[1])
			text := detailPress(t, a, view+"/integration\r")
			if a.tab != checksTab || len(a.local.hits) == 0 || !strings.Contains(text, "n/N") {
				t.Fatalf("%s %s", view, text)
			}
			if !a.canOpenJobLog() {
				continue
			}
			text = detailPress(t, a, "/lint\r\r")
			if len(a.local.hits) == 0 || a.jobLog != nil {
				t.Fatalf("searched success opened wrong log: %s", text)
			}
			text = detailPress(t, a, "/integration\r\r")
			if a.jobLog == nil || !strings.Contains(a.jobLog.target().Check.Name, "integration") {
				t.Fatal(text)
			}
			detailPress(t, a, "\x1b]")
			if a.local.query != "" {
				t.Fatal("workflow change leaked search")
			}
		}
	}
}

func TestSearchJobPinsConcreteFailure(t *testing.T) {
	a := demoDashboard(t, "en", 84, 20)
	pr := &a.prs[0]
	pr.Workflows = nil
	pr.Checks = []review.Check{
		{Name: "test-x", JobID: 40, State: review.Failing},
		{Name: "test-y", JobID: 50, State: review.Failing},
	}
	detailPress(t, a, "4/test\rn")
	pr.Checks[0], pr.Checks[1] = pr.Checks[1], pr.Checks[0]
	a.frame()
	if a.local.index != 0 {
		t.Fatal("lost matched job on reorder")
	}
	pr.Checks = pr.Checks[1:]
	a.frame()
	detailPress(t, a, "\r")
	if a.jobLog != nil {
		t.Fatal("opened a different failure after replacement")
	}
	detailPress(t, a, "n\r")
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 40 {
		t.Fatal("explicit navigation did not reselect remaining failure")
	}
}
