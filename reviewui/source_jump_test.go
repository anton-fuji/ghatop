package reviewui

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/logview"
	"github.com/anton-fuji/ghatop/review"
)

func TestJumpSource(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	git("init", "-q")
	git("remote", "add", "origin", "git@github.com:Team/repo.git")
	for _, name := range []string{"a/filter_test.go", "a/common.go", "b/common.go", "b/file with spaces.go", "b/moved.go", "b/app.ts"} {
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("a/filter_test.go", "sym.go"); err != nil {
		t.Fatal(err)
	}
	git("add", "a", "b", "sym.go")
	if err := os.Rename("b/moved.go", "local.go"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../a/filter_test.go", "b/moved.go"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "b"))
	for _, name := range []string{"filter_test.go", "a/filter_test.go", "./a/filter_test.go", "/home/runner/work/repo/repo/a/filter_test.go", "/github/workspace/a/filter_test.go"} {
		if path, notice := trackedSource(t.Context(), "team/repo", name); path != filepath.Join(root, "a/filter_test.go") {
			t.Errorf("%s => %s %v", name, path, notice)
		}
	}
	for _, name := range []string{"common.go", "../a/filter_test.go", "/tmp/filter_test.go", "local.go", "sym.go", "moved.go", "b/../a/filter_test.go", "./.git/config"} {
		if path, _ := trackedSource(t.Context(), "team/repo", name); path != "" {
			t.Errorf("unexpected %s => %s", name, path)
		}
	}
	if path, _ := trackedSource(t.Context(), "team/other", "filter_test.go"); path != "" {
		t.Fatal("origin mismatch opened a file")
	}
	t.Setenv("EDITOR", "nvim -u NONE")
	v := newJobLogView([]review.CIFailure{{}}, 0)
	log := review.JobLog{Lines: []string{"start", "filter_test.go:24: error", `File "file with spaces.go", line 9`, "b/app.ts(7,15): error TS2345"}, FailedLine: 1}
	v.Layout(log, 40, 10, false)
	a := app{jobLog: v, pages: map[pageKey]pageData{v.key(): {log: log}}}
	a.View = review.DefaultView()
	a.jumpSource(t.Context())
	if a.editor != nil || !strings.Contains(a.label(a.status), "filter_test.go:24") {
		t.Fatalf("unexpected demo jump: %v", a.status)
	}
	a.View.Source, a.View.Repo = "github", "team/repo"
	a.jumpSource(t.Context())
	if a.editor == nil || !slices.Equal(a.editor.Args, []string{"nvim", "-u", "NONE", "+24", filepath.Join(root, "a/filter_test.go")}) {
		t.Fatalf("wrong editor: %v", a.editor)
	}
	a.editor = nil
	a.searchJobLog("spaces")
	a.jumpSource(t.Context())
	if a.editor == nil || !slices.Equal(a.editor.Args, []string{"nvim", "-u", "NONE", "+9", filepath.Join(root, "b/file with spaces.go")}) {
		t.Fatalf("wrong search match: %v", a.editor)
	}
	a.editor = nil
	t.Setenv("EDITOR", `nvim -c "set number"`)
	for _, key := range "]egf" {
		a.handleKey(t.Context(), key, nil, nil)
	}
	if a.editor == nil || !slices.Equal(a.editor.Args, []string{"nvim", "-c", "set number", "+7", filepath.Join(root, "b/app.ts")}) {
		t.Fatalf("wrong TypeScript diagnostic: %v", a.editor)
	}
	a.editor = nil
	t.Setenv("EDITOR", `nvim -c "bad quote`)
	a.jumpSource(t.Context())
	if a.editor != nil || !strings.Contains(a.label(a.status), "$EDITOR") {
		t.Fatalf("invalid EDITOR should not run: %v %v", a.editor, a.status)
	}
}

func TestSourceEditorArgv(t *testing.T) {
	path := "/tmp/$(false); demo.go"
	for editor, want := range map[string][]string{
		"":            {"vi", "+20", path},
		"code --wait": {"code", "--wait", "--goto", path + ":20"},
		"hx":          {"hx", path + ":20"},
		`"/Applications/My Editor/bin/code" --wait`:          {"/Applications/My Editor/bin/code", "--wait", "--goto", path + ":20"},
		`my\ editor -c 'set number' -t="" ''`:                {"my editor", "-c", "set number", "-t=", "", "+20", path},
		`nvim -c "say \"hello\" \s" -- "$HOME" '$(false)' ;`: {"nvim", "-c", `say "hello" \s`, "--", "$HOME", "$(false)", ";", "+20", path},
		`vim -c set\ number -c 'a'\''b'`:                     {"vim", "-c", "set number", "-c", "a'b", "+20", path},
	} {
		t.Setenv("EDITOR", editor)
		if got := sourceEditor(t.Context(), path, "20").Args; !slices.Equal(got, want) {
			t.Errorf("unexpected argv %q", got)
		}
	}
}

func TestInvalidSourceEditor(t *testing.T) {
	for _, value := range []string{`""`, `'' arg`, `vim "unfinished`, `vim '\`, `vim \`, "vi\nrm"} {
		t.Setenv("EDITOR", value)
		if got := sourceEditor(t.Context(), "/tmp/test.go", "3"); got != nil {
			t.Errorf("editor %q should have been rejected: %v", value, got.Args)
		}
	}
}

func TestSourceDiagnostics(t *testing.T) {
	for line, want := range map[string]string{
		"src/app.ts(7,15): error TS2345":                              "src/app.ts:7",
		"##[error]src/注文.tsx(33,7): error TS123":                      "src/注文.tsx:33",
		"  --> src/lib.rs:72:13":                                      "src/lib.rs:72",
		"at service (/home/runner/work/repo/repo/src/ui.js:11:3)":     "/home/runner/work/repo/repo/src/ui.js:11",
		"at org.example.Foo.run(Foo.java:15)":                         "Foo.java:15",
		"[ERROR] src/main/Foo.java:[33,2] syntax error":               "src/main/Foo.java:33",
		"e: src/app.kt: (1, 6): Unresolved reference":                 "src/app.kt:1",
		"tests/Foo.cs(12, 15, 12, 19): error CS123":                   "tests/Foo.cs:12",
		"at Test.Foo() in src/Task.cs:line 35":                        "src/Task.cs:35",
		"::error file=src/test.ts,col=4,line=3::see also other.ts:42": "src/test.ts:3",
		`File "py tests/a.py", line 27, in test`:                      "py tests/a.py:27",
		"  filter_test.go:24: mismatch":                               "filter_test.go:24",
		"2026-11-11T11:12:13.42Z":                                     "",
		"call(12,3)":                                                  "",
		"src/app.ts(7,broken)":                                        "",
		"https://docs.example.org:443":                                "",
	} {
		if got := sourceLocation(line); got != want || logview.Diagnostic(line) != (want != "") {
			t.Errorf("%q: got %q diagnostic=%v, want %q", line, got, logview.Diagnostic(line), want)
		}
	}
}

func TestDiagnosticLineAfterOmission(t *testing.T) {
	v := jobLogView{}
	log := review.JobLog{Lines: []string{"setup", "##[error]failed", "test.go:7: mismatch"}, OmittedBefore: 3000}
	v.Layout(log, 40, 10, false)
	if got := v.errorLabel(log); got != "! 1/2  L3002" {
		t.Fatalf("unexpected original log number: %q", got)
	}
	v.ErrorIndex = 1
	if got := v.errorLabel(log); got != "! 2/2  test.go:7" {
		t.Fatalf("source location offset incorrectly: %q", got)
	}
}
