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
	v := newJobLogView([]review.CIFailure{{}}, 0)
	log := review.JobLog{Lines: []string{
		strings.Repeat("x", 239) + "FAIL",
		"\t" + strings.Repeat("界", 33) + "失敗",
	}}
	v.Layout(log, 24, 10, false)
	a := app{jobLog: v, pages: map[pageKey]pageData{v.key(): {log: log}}}
	for query, want := range map[string]int{"fail": 9, "失敗": 13, "ail": 10} {
		a.searchJobLog(query)
		if v.Top != want {
			t.Errorf("search %q landed on row %d, want %d", query, v.Top, want)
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
			if a.handleKey(t.Context(), key, nil, nil) || a.jobLog != log {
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
	if a.prompt != commandPrompt || !a.handleKey(t.Context(), '\r', nil, nil) {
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

func TestLogSourceAndChord(t *testing.T) {
	for line, want := range map[string]string{
		"  pkg/注文_test.go:24: got 3":                 "pkg/注文_test.go:24",
		"src/app.ts:42:7: error":                     "src/app.ts:42",
		"::error file=src/app.ts,line=6,col=2::oops": "src/app.ts:6",
		`  File "dir/a b.py", line 8, in run`:        "dir/a b.py:8",
		"10:05:15 runtime":                           "",
	} {
		if got := sourceLocation(line); got != want {
			t.Errorf("%q: got %q", line, got)
		}
	}
	a := mouseApp()
	a.width, a.height = 32, 12
	v := newJobLogView([]review.CIFailure{{PRNumber: 1}, {PRNumber: 2}}, 0)
	a.jobLog = v
	lines := []string{"Run", "ok", "ok", "ok", "ok", "ok", "foo_test.go:42: mismatch", "--- FAIL: TestA", "##[error]exit"}
	a.pages = map[pageKey]pageData{v.key(): {log: review.JobLog{Lines: lines, FailedLine: 0}}}
	if got := dashboardText(t, a); !strings.Contains(got, "foo_test.go:42") || v.Top == 0 {
		t.Fatal(got)
	}
	press := func(keys string) {
		for _, key := range keys {
			a.handleKey(t.Context(), key, nil, nil)
		}
	}
	press("]e")
	if v.index != 0 || v.Match != 7 || v.timeout != nil {
		t.Fatal("chord switched job or missed error")
	}
	press("[e[e")
	if v.Match != 8 || v.index != 0 {
		t.Fatal("previous error did not wrap")
	}
	press("/[e]\r")
	if v.Query != "[e]" || v.timeout != nil {
		t.Fatal("search consumed chord")
	}
	press("]")
	a.finishLogChord()
	if v.index != 1 || v.timeout != nil || len(v.Errors) != 0 {
		t.Fatal("single bracket did not switch jobs")
	}
}

func TestRepositoryLogNavigation(t *testing.T) {
	for _, locale := range []string{"ja", "en"} {
		for _, size := range [][2]int{{32, 12}, {120, 28}} {
			a := mouseApp()
			a.width, a.height = size[0], size[1]
			a.View.Source, a.View.Repo, a.View.Scope, a.View.Locale = "github", "team/project", "all", locale
			a.Agent = "test"
			a.runs.open = true
			a.openRunLog(review.Check{RunID: 139, JobID: 241, Name: "lint", State: review.Passing})
			v := a.jobLog
			if a.runs.open || v == nil || !v.repository {
				t.Fatal("repository log did not take focus")
			}
			key, load := a.pageRequest()
			if key.pr != 0 || key.run != 139 || key != v.key() || load == nil {
				t.Fatal("log used PR selection")
			}
			a.pages = map[pageKey]pageData{key: {log: review.JobLog{FailedLine: -1, Lines: []string{"start", "first hit", "second hit"}}}}
			got := dashboardText(t, a)
			if !strings.Contains(got, "139") || !strings.Contains(got, "✓ lint") || strings.Contains(got, "#0") {
				t.Fatal(got)
			}
			press := func(keys string) {
				for _, k := range keys {
					if a.handleKey(t.Context(), k, nil, nil) {
						t.Fatalf("unexpected exit on %q", keys)
					}
				}
			}
			a.prReplaced = true
			if strings.Contains(a.footerStatus(a.width), a.tr("PR変更", "PR changed")) {
				t.Fatal("unrelated PR warning in Actions log")
			}
			a.prReplaced = false
			press(" ")
			if strings.Contains(a.footerStatus(a.width), a.tr("CI共有", "send CI")) {
				t.Fatal("cannot share this job")
			}
			press("\x1b")
			press("/hit\rn")
			if v.Match != 2 {
				t.Fatal("forward search")
			}
			press("N")
			if v.Match != 1 {
				t.Fatal("reverse search")
			}
			press("z")
			if f := dashboardText(t, a); strings.Contains(f, "#0") || !strings.Contains(f, "Run 139") {
				t.Fatal(f)
			}
			press("z")
			for _, key := range []rune{compareLogs, jumpFile, sendCI} {
				for _, entry := range a.paletteMatches("") {
					if entry.action == key {
						t.Fatalf("PR action available in palette: %v", entry)
					}
				}
				if strings.Contains(a.jobLogHints(a.width), shortcut(key)) {
					t.Fatalf("PR action advertised: %q", a.jobLogHints(a.width))
				}
			}
			for _, keys := range []string{"gd", "gf", " c"} {
				a.status = message{}
				press(keys)
				want := prLogOnly
				if keys == " c" {
					want = a.failureSelectionIssue()
				}
				if a.status != want || a.editor != nil || a.jobLog != v || len(a.selectedFailures()) != 0 {
					t.Fatalf("PR action %q escaped the repository context", keys)
				}
			}
			press("\x1b")
			if !a.runs.open || a.jobLog != nil || a.selected != 1 || len(a.pages) != 0 {
				t.Fatal("Esc did not restore the job list")
			}
		}
	}
}

func TestCountedErrorJumpsConsumeCount(t *testing.T) {
	a := demoDashboard(t, "en", 32, 12)
	a.bind.vim = true
	detailPress(t, a, "4gt\r")
	v := a.jobLog
	lines := make([]string, 30)
	for _, i := range []int{3, 7, 11, 15, 19} {
		lines[i] = "##[error] failure"
	}
	a.pages[v.key()] = pageData{log: review.JobLog{Lines: lines, FailedLine: 3}}
	a.frame()
	check := func(keys string, want int) {
		t.Helper()
		detailPress(t, a, keys)
		if v.ErrorIndex != want || a.count != 0 || v.timeout != nil || v.bracketCount != 0 {
			t.Fatalf("%q: index=%d count=%d pending=%d", keys, v.ErrorIndex, a.count, v.bracketCount)
		}
	}
	check("2]e", 2)
	top := v.Top
	check("j", -1)
	if v.Top != top+1 {
		t.Fatalf("j moved %d rows", v.Top-top)
	}
	check("2[e", 0)
	check("2[e", 3)
	check("999999]e", 2)
	check("3]\x1b", 2)
	detailPress(t, a, "2[")
	a.finishLogChord()
	if a.count != 0 || v.bracketCount != 0 || v.timeout != nil {
		t.Fatal("timeout retained count")
	}
	var err error
	a.bind.logs, err = compileKeys(map[string]string{"next_error": "J", "previous_error": "K"}, logsNames)
	if err != nil {
		t.Fatal(err)
	}
	check("2J", 4)
	check("2K", 2)
	check("2]e", 2)
}
