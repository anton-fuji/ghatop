package reviewui

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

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
	for _, name := range []string{"a/filter_test.go", "a/common.go", "b/common.go", "b/file with spaces.go", "b/moved.go"} {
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
	v := &jobLogView{targets: []review.CIFailure{{}}, match: -1}
	log := review.JobLog{Lines: []string{"start", "filter_test.go:24: error", `File "file with spaces.go", line 9`}, FailedLine: 1}
	v.wrap(log, 40)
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
}

func TestSourceEditorArgv(t *testing.T) {
	path := "/tmp/$(false); demo.go"
	for editor, want := range map[string][]string{
		"":            {"vi", "+20", path},
		"code --wait": {"code", "--wait", "--goto", path + ":20"},
		"hx":          {"hx", path + ":20"},
	} {
		t.Setenv("EDITOR", editor)
		if got := sourceEditor(t.Context(), path, "20").Args; !slices.Equal(got, want) {
			t.Errorf("unexpected argv %q", got)
		}
	}
}
