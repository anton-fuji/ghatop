package reviewui

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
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
			if lang == "ja" {
				a.prs = nil
			}
			a.startRuns(t.Context())
			if !a.runs.open || a.runs.pending == nil {
				t.Fatal("must show runs before PR fetch")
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
				a.runs.Rows[1].Event = "workflow_dispatch"
				if f := dashboardText(t, a); !strings.Contains(f, "workflow_dispatch") {
					t.Fatal(f)
				}
			}
			press("gg")
			if a.runs.Index != 0 || a.prefix != 0 {
				t.Fatal("jump to top")
			}
			a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 19}, {ID: 18}, {ID: 17}}})
			if a.runs.Index != 1 {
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

func TestActionsSelectionAndSearch(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, lang := range []string{"ja", "en"} {
		a := linkApp(t)
		a.width, a.height, a.View.Locale = 32, 12, lang
		a.runs.open = true
		// Never start a real gh process from this test.
		a.Sources = map[string]review.Source{"github": func(context.Context, review.View) ([]review.PR, error) {
			t.Fatal("unexpected refresh")
			return nil, nil
		}}
		step := func(keys string) string {
			t.Helper()
			for _, k := range keys {
				if a.handleKey(t.Context(), k, nil, nil) {
					t.Fatalf("unexpected exit %q", keys)
				}
			}
			return dashboardText(t, a)
		}
		start := time.Date(2026, 1, 1, 1, 2, 3, 0, time.UTC)
		ci := review.RepositoryRun{ID: 101, Name: "CI build", Branch: "main", Event: "push", Conclusion: "failure", Started: start, Updated: start.Add(78 * time.Second)}
		nightly := review.RepositoryRun{ID: 102, Name: "Nightly", Branch: "dev", Event: "schedule", Conclusion: "success"}
		a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{nightly, ci}})
		if f := step("j"); !strings.Contains(f, "1m 18s") || strings.Contains(f, "~1m") {
			t.Fatal(f)
		}
		if f := step("?/branch"); !strings.Contains(f, "branch:main") {
			t.Fatal(f)
		}
		step("\x1b\x1b")
		if !a.runs.open || a.helpOpen || a.runs.Index != 1 {
			t.Fatal("help lost selection")
		}
		for _, query := range []string{"workflow:CI branch:main status:failure", "main 失敗", "build PUSH"} {
			step("/" + query + "\r")
			if link, _ := a.currentLink(); !strings.HasSuffix(link.url, "/101") || len(a.runs.Rows) != 1 {
				t.Fatalf("search %q: %+v", query, a.runs)
			}
			step("\x1b")
		}
		step("/missing\r\r")
		if a.runs.Parent() != nil || len(a.runs.Rows) != 0 {
			t.Fatal("empty filter opened a job")
		}
		step("\x1bG")
		a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{nightly}})
		for i := 0; i < 2; i++ {
			if f := step("oy\r"); !strings.Contains(f, a.tr("再選択", "reselect")) || a.linkResult != nil || a.runs.Parent() != nil {
				t.Fatal(f)
			}
			if link, _ := a.currentLink(); link.url != "" {
				t.Fatal("link was retargeted")
			}
			a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{nightly}})
		}
		step("j\r")
		if a.runs.Parent() == nil {
			t.Fatal("cannot reselect")
		}
		job := review.RepositoryJob{ID: 301, RunID: 102, Name: "unit", Status: "completed", Conclusion: "success", Started: start, Completed: start.Add(12 * time.Second)}
		a.acceptRuns(actionsview.Result{Jobs: []review.RepositoryJob{job}})
		if f := step(""); !strings.Contains(f, "12s") {
			t.Fatal(f)
		}
		job.ID = 302
		a.acceptRuns(actionsview.Result{Jobs: []review.RepositoryJob{job}})
		step("oy\r")
		if a.jobLog != nil || a.linkResult != nil {
			t.Fatal("replacement job opened")
		}
		clickAt(t, a, image.Pt(4, 2), 100)
		step("\r")
		if a.jobLog == nil || a.jobLog.target().Check.JobID != 302 {
			t.Fatal("job mismatch")
		}
		if target, _ := a.currentLink(); !strings.HasSuffix(target.url, "/102/job/302") {
			t.Fatal(target)
		}
		step("\x1b\x1b")
		if !a.runs.open || a.runs.Parent() != nil || a.runs.Rows[a.runs.Index].ID != 102 {
			t.Fatal("lost parent run")
		}
	}
}

func TestActionsFilteredSelectionDropsOnRecovery(t *testing.T) {
	a := linkApp(t)
	a.width, a.height = 32, 12
	a.runs.open = true
	a.runs.SetQuery("status:failure")
	first := review.RepositoryRun{ID: 100, Name: "build", Conclusion: "failure"}
	next := review.RepositoryRun{ID: 101, Name: "test", Conclusion: "failure"}
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{first, next}})
	first.Conclusion = "success"
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{first, next}})
	if len(a.runs.Rows) != 1 || !a.runs.Missing {
		t.Fatal("failure filter silently changed target")
	}
	for _, k := range "?\x1b\x1b" {
		a.handleKey(t.Context(), k, nil, nil)
	}
	if link, _ := a.currentLink(); link.url != "" {
		t.Fatal("closing help or clearing filter must not reselect")
	}
	a.handleKey(t.Context(), 'G', nil, nil)
	if link, _ := a.currentLink(); !strings.HasSuffix(link.url, "/101") {
		t.Fatal(link)
	}
}

func TestActionsNarrowEnterHints(t *testing.T) {
	for _, lang := range []string{"ja", "en"} {
		a := linkApp(t)
		a.width, a.height, a.View.Locale = 32, 12, lang
		a.runs.open = true
		a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 12, Name: "build"}}})
		if got := dashboardText(t, a); !strings.Contains(got, "Enter "+a.tr("ジョブ", "Jobs")) {
			t.Fatal(got)
		}
		a.runs.OpenJobs()
		a.acceptRuns(actionsview.Result{Jobs: []review.RepositoryJob{{ID: 13, RunID: 12, Name: "unit"}}})
		if got := dashboardText(t, a); !strings.Contains(got, "Enter "+a.tr("ログ", "Log")) {
			t.Fatal(got)
		}
	}
}

func TestJobMenuRefreshesFinishedParent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("CALLS", filepath.Join(dir, "calls"))
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(`#!/bin/sh
echo "$2" >> "$CALLS"
case "$2" in
 */runs/17/jobs\?*) echo "$JOBS";;
 */runs/17) echo "$PARENT";;
 *) exit 1;;
esac`), 0700); err != nil {
		t.Fatal(err)
	}
	a := linkApp(t)
	a.runs.open = true
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 17, WorkflowID: 10, Name: "CI", Attempt: 1, Status: "in_progress"}}})
	press := func(key rune) { a.handleKey(t.Context(), key, nil, nil) }
	fetch := func(key rune) {
		t.Helper()
		press(key)
		if a.runs.pending == nil {
			t.Fatal("expected jobs request")
		}
		a.acceptRuns(<-a.runs.pending)
		if a.runs.Err != nil {
			t.Fatal(a.runs.Err)
		}
	}
	t.Setenv("JOBS", `{"jobs":[{"id":31,"run_id":17,"run_attempt":1,"name":"lint","status":"in_progress"}]}`)
	fetch('\r')
	t.Setenv("JOBS", `{"jobs":[{"id":31,"run_id":17,"run_attempt":1,"name":"lint","status":"completed","conclusion":"failure"}]}`)
	t.Setenv("PARENT", `{"id":17,"workflow_id":10,"name":"CI","run_attempt":1,"status":"completed","conclusion":"failure"}`)
	fetch('r')
	fetch('r')
	press('a')
	op := a.runs.op
	if len(op.choices) != 1 || op.choices[0] != "job" || op.request.JobID != 31 || op.request.Attempt != 1 {
		t.Fatal(op)
	}
	calls, err := os.ReadFile(os.Getenv("CALLS"))
	if err != nil || strings.Count(string(calls), "/runs/17\n") != 1 {
		t.Fatalf("parent API count: %s %v", calls, err)
	}
	press(27)
	t.Setenv("JOBS", `{"jobs":[{"id":32,"run_id":17,"run_attempt":2,"status":"completed","conclusion":"failure"}]}`)
	t.Setenv("PARENT", `{"id":17,"workflow_id":10,"name":"CI","run_attempt":2,"status":"completed","conclusion":"failure"}`)
	fetch('r')
	press('a')
	if !a.runs.Missing || a.runs.op.stage != opClosed {
		t.Fatal("new job silently selected")
	}
	press('j')
	press('a')
	if a.runs.op.request.Attempt != 2 || a.runs.op.request.JobID != 32 {
		t.Fatal("old attempt reused")
	}
}

func TestActionsPaletteAndPRSwitch(t *testing.T) {
	for _, lang := range []string{"ja", "en"} {
		for _, size := range [][2]int{{32, 12}, {120, 28}} {
			a := demoDashboard(t, lang, size[0], size[1])
			a.View.Source = "github"
			a.Sources = map[string]review.Source{"github": func(context.Context, review.View) ([]review.PR, error) { panic("unexpected request") }}
			a.runs.open = true
			a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Name: "Linux"}, {ID: 2, Name: "macOS"}}})
			press := func(keys string) {
				t.Helper()
				for _, k := range keys {
					if a.handleKey(t.Context(), k, nil, nil) {
						t.Fatalf("unexpected exit: %q", keys)
					}
				}
			}
			press("j")
			before := dashboardText(t, a)
			if !strings.Contains(before, "Tab PRs") || strings.Contains(before, "#128") {
				t.Fatal(before)
			}
			press(":qui\r")
			if a.prompt != commandPrompt || string(a.input) != "q" {
				t.Fatal("partial quit not completed")
			}
			press("\x1b")
			if dashboardText(t, a) != before {
				t.Fatal("palette did not restore runs")
			}
			press("\x10find\rmac\r")
			if len(a.runs.Rows) != 1 || a.runs.Rows[0].ID != 2 {
				t.Fatal(a.runs.Rows)
			}
			press(":help\r")
			if !a.helpOpen {
				t.Fatal("no help")
			}
			press("\x1b:prs\r")
			if a.runs.open || a.runs.pending != nil {
				t.Fatal("PR switch failed")
			}
			press(":runs\r\r")
			if a.runs.Parent() == nil || a.runs.Parent().ID != 2 {
				t.Fatal("lost run selection")
			}
			a.acceptRuns(actionsview.Result{Jobs: []review.RepositoryJob{{ID: 3, RunID: 2, Name: "build"}}})
			press(":")
			dashboardText(t, a)
			if a.prompt != commandPrompt {
				t.Fatal("missing jobs palette")
			}
			press("\x1b\t:runs\r")
			if !a.runs.open || a.runs.Parent() != nil || a.runs.Query != "mac" || len(a.runs.Rows) != 1 {
				t.Fatal("lost filtered run")
			}
			dashboardText(t, a)
			clickAt(t, a, image.Pt(a.width-6, a.height-1), 100)
			if a.runs.open {
				t.Fatal("PR click failed")
			}
		}
	}
}

func TestActionsStartExclusions(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.View.Scope = "all"
	a.startRuns(t.Context())
	if a.runs.open {
		t.Fatal("demo should open PRs")
	}
	a.View.Source = "github"
	a.StartOnPRs = true
	a.startRuns(t.Context())
	if a.runs.open {
		t.Fatal("explicit PR view ignored")
	}
	a.StartOnPRs = false
	a.View.Scope = "requested"
	a.startRuns(t.Context())
	if a.runs.open {
		t.Fatal("requested scope should open PRs")
	}
}

func TestActionTimeLabels(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		seconds int
		want    string
	}{
		{5, "5s"}, {60, "1m"}, {452, "7m 32s"}, {3600, "1h"}, {3605, "1h 5s"}, {5025, "1h 23m 45s"},
	} {
		start := now.Add(-time.Duration(tc.seconds) * time.Second)
		job := review.RepositoryJob{Started: start, Completed: now, Status: "completed", Conclusion: "success"}
		var model actionsview.Model
		model.Apply(actionsview.Result{Jobs: []review.RepositoryJob{job}})
		row := model.Rows[0]
		if got := actionDuration(row, now, 14); got != tc.want {
			t.Errorf("job: got %q want %q", got, tc.want)
		}

	}
	var s runsState
	s.open = true
	start := now.Add(-452 * time.Second)
	s.Apply(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Created: start.Add(-time.Hour), Started: start, Status: "in_progress"}, {ID: 2, Status: "queued"}, {ID: 3, Status: "in_progress"}}})
	if d := s.clockDelay(now, 32, 12); d != time.Second {
		t.Fatal(d)
	}
	for i, want := range []string{"◷ 7m 32s", "—", "—"} {
		if got := actionDuration(s.Rows[i], now, 14); got != want {
			t.Errorf("row %d: %q", i, got)
		}
	}
	if got := actionDuration(s.Rows[0], now.Add(time.Second), 14); got != "◷ 7m 33s" {
		t.Fatal(got)
	}
}

func TestActionStartedTime(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, lang := range []string{"en", "ja"} {
		a := demoDashboard(t, lang, 120, 28)
		for _, tc := range []struct {
			age    time.Duration
			ja, en string
		}{
			{-time.Second, "0秒前", "0s ago"}, {59 * time.Second, "59秒前", "59s ago"}, {2 * time.Minute, "2分前", "2m ago"}, {time.Hour, "1時間前", "1h ago"}, {24 * time.Hour, "1日前", "1d ago"},
		} {
			if got := a.actionAge(now.Add(-tc.age), now); got != a.tr(tc.ja, tc.en) {
				t.Fatal(got)
			}
		}
		a.runs.open = true
		start := now.Add(-125 * time.Second)
		a.runs.Apply(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Name: "CI", Created: start.Add(-time.Hour), Started: start, Updated: now, Status: "completed", Conclusion: "success"}}})
		if d := a.runs.clockDelay(now, 120, 28); d != 55*time.Second {
			t.Fatal(d)
		}
		if d := a.runs.clockDelay(now, 32, 12); d != 0 {
			t.Fatal(d)
		}
		f := dashboardText(t, a)
		for _, want := range []string{a.tr("開始", "Started"), start.Local().Format("2006/01/02 15:04:05"), "2m 5s"} {
			if !strings.Contains(f, want) {
				t.Fatalf("missing %q: %s", want, f)
			}
		}
	}
}
