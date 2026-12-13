package reviewui

import (
	"errors"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestJobLogSharesTheDisplayedMatrixInstance(t *testing.T) {
	view := review.DefaultView()
	view.Source, view.Repo = "github", "team/project"
	first := review.Check{Name: "test (go1)", State: review.Failing, RunID: 7, JobID: 21}
	second := review.Check{Name: "test (go2)", State: review.Failing, RunID: 7, JobID: 22}
	other := review.Check{Name: "lint", State: review.Failing, RunID: 7, JobID: 23}
	pr := review.PR{Number: 9, Checks: []review.Check{first, second, other}, Workflows: []review.Workflow{{
		RunID: 7, HasGraph: true, Jobs: []review.Job{
			{ID: "test", Checks: []review.Check{first, second}},
			{ID: "lint", Checks: []review.Check{other}},
		},
	}}}
	a := app{Options: Options{View: view}, selected: pr.Number, prs: []review.PR{pr},
		tab: checksTab, detailFocus: true, pages: make(map[pageKey]pageData)}
	a.openJobLog()
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 21 {
		t.Fatalf("unexpected initial log: %+v", a.jobLog)
	}
	firstKey := a.jobLog.key()
	if got := a.selectedFailures(); len(got) != 0 {
		t.Fatalf("log still loading can be shared: %+v", got)
	}
	a.pages[firstKey] = pageData{err: errors.New("Actions job no longer matches the selected run")}
	if got := a.selectedFailures(); len(got) != 0 {
		t.Fatalf("a log fetch error allowed a report: %+v", got)
	}
	a.pages[firstKey] = pageData{log: review.JobLog{FailedStep: "Run old tests"}}
	a.handleJobLogKey(']')
	secondKey := a.jobLog.key()
	if secondKey == firstKey {
		t.Fatal("matrix instances share a cache key")
	}
	a.pages[secondKey] = pageData{log: review.JobLog{FailedStep: "Run new tests"}}
	a.runReplaced = true
	got := a.selectedFailures()
	if len(got) != 1 || got[0].Check.JobID != 22 || got[0].FailedStep != "Run new tests" {
		t.Fatalf("unexpected log report: %+v", got)
	}
	a.handleJobLogKey(27)
	a.runReplaced = false
	got = a.selectedFailures()
	if len(got) != 3 {
		t.Fatalf("Checks should still share the run: %+v", got)
	}
	a.moveCheckJob('}')
	a.openJobLog()
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 23 {
		t.Fatalf("navigation did not choose the next failed job: %+v", a.jobLog)
	}
}

func TestLogSearchLocatesStartAcrossRows(t *testing.T) {
	v := &jobLogView{targets: []review.CIFailure{{}}, match: -1}
	log := review.JobLog{Lines: []string{
		strings.Repeat("x", 239) + "FAIL",
		"\t" + strings.Repeat("界", 33) + "失敗",
	}}
	v.wrap(log, 24)
	a := app{jobLog: v, pages: map[pageKey]pageData{v.key(): {log: log}}}
	for query, want := range map[string]int{"fail": 9, "失敗": 13, "ail": 10} {
		a.searchJobLog(query)
		if v.top != want {
			t.Errorf("search %q landed on row %d, want %d", query, v.top, want)
		}
	}
}

func TestLogPaletteKeepsJobUntilCommandExecutes(t *testing.T) {
	a := mouseApp()
	a.openTab(checksTab)
	a.openJobLog()
	log := a.jobLog
	if log == nil {
		t.Fatal("expected log")
	}
	typeKeys := func(keys string) {
		t.Helper()
		for _, key := range keys {
			if a.handleKey(t.Context(), key, nil, nil, nil) || a.jobLog != log {
				t.Fatalf("left log while typing %q", keys)
			}
		}
	}
	typeKeys(":ci-s\r")
	if a.prompt != commandPrompt || string(a.input) != "ci-send" || a.ciStatus != (message{}) {
		t.Fatal("partial command should only complete")
	}
	typeKeys("\r")
	if a.prompt != noPrompt || !strings.Contains(a.ciStatus.en, "--agent") {
		t.Fatal("ci-send not dispatched")
	}
	typeKeys("\x10find\r")
	if a.prompt != logSearchPrompt {
		t.Fatal("Ctrl+P find did not search the log")
	}
	typeKeys("\x1b:quit")
	if a.prompt != commandPrompt || !a.handleKey(t.Context(), '\r', nil, nil, nil) {
		t.Fatal("quit should require Enter")
	}
}

func TestJobLogErrorGutterAndSearch(t *testing.T) {
	a := mouseApp()
	a.openTab(checksTab)
	a.openJobLog()
	a.pages = map[pageKey]pageData{a.jobLog.key(): {log: review.JobLog{FailedLine: 0, Lines: []string{"Run tests", "--- FAIL: TestJob", "##[error]Process failed", "expected FAIL: string"}}}}
	got := dashboardText(t, a)
	for _, want := range []string{"× 1│", "! 2│", "! 3│", "  4│"} {
		if !strings.Contains(got, want) {
			t.Fatal(got)
		}
	}
	a.searchJobLog("TestJob")
	if got := dashboardText(t, a); !strings.Contains(got, "›!2│") {
		t.Fatal(got)
	}
}
