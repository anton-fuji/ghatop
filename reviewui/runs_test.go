package reviewui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func TestRecentActions(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(`#!/bin/sh
case "$2" in
repos/team/project/actions/runs?per_page=30)
echo '{"workflow_runs":[{"id":18,"name":"CI","head_branch":"main","event":"push","conclusion":"success","created_at":"2026-10-03T16:44:00Z"},{"id":17,"name":"Nightly","head_branch":"main","event":"schedule","conclusion":"failure","created_at":"2026-10-03T02:00:00Z"}]}' ;;
*) exit 1 ;;
esac`), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("GH_HOST", "github.com")
	for _, lang := range []string{"ja", "en"} {
		for _, size := range [][2]int{{22, 9}, {32, 12}, {120, 28}} {
			a := demoDashboard(t, lang, size[0], size[1])
			a.View.Source, a.View.Scope, a.View.Repo = "github", "all", "team/project"
			l := newEventLoop(a, nil, nil, nil)
			a.helpOpen = lang == "ja"
			l.fetched <- fetchResult{}
			l.next(t.Context(), nil, nil)
			if a.helpOpen {
				if a.runs.open {
					t.Fatal("actions covered help")
				}
				l.input(t.Context(), term.Event{Key: 27})
			}
			if !a.runs.open || a.runs.pending == nil {
				t.Fatal("empty repository must show runs")
			}
			for a.runs.pending != nil {
				l.next(t.Context(), nil, nil)
			}
			if f := dashboardText(t, a); !strings.Contains(f, "Actions 1/2") || !strings.Contains(f, "CI") || !strings.Contains(f, "push") {
				t.Fatal(f)
			}
			press := func(keys string) {
				for _, key := range keys {
					a.handleKey(t.Context(), key, nil, nil)
				}
			}
			press("j")
			if f := dashboardText(t, a); !strings.Contains(f, "Nightly") || !strings.Contains(f, "failure") {
				t.Fatal(f)
			}
			link, _ := a.currentLink()
			if link.url != "https://github.com/team/project/actions/runs/17" {
				t.Fatal(link)
			}
			if size[0] == 32 {
				a.runs.rows[1].Event = "workflow_dispatch"
				if f := dashboardText(t, a); !strings.Contains(f, "workflow_dispatch") {
					t.Fatal(f)
				}
			}
			press("gg")
			if a.runs.index != 0 || a.prefix != 0 {
				t.Fatal("jump to top")
			}
			a.acceptRuns(runsResult{rows: append([]review.RepositoryRun{{ID: 19}}, a.runs.rows...)})
			if a.runs.index != 1 {
				t.Fatal("selection changed on refresh")
			}
			press("\x1b")
			if a.runs.open {
				t.Fatal("Esc")
			}
			press(":runs\r")
			if !a.runs.open || a.runs.pending == nil {
				t.Fatal("manual open")
			}
			a.acceptRuns(<-a.runs.pending)
		}
	}
}
