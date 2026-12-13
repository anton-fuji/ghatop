package reviewui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func linkApp(t *testing.T) *app {
	t.Helper()
	t.Setenv("GH_HOST", "")
	a := mouseApp()
	a.View.Source, a.View.Repo, a.View.Scope = "github", "team/project", "all"
	a.pages = map[pageKey]pageData{}
	return a
}

func TestCurrentLinkFollowsFocusAndJob(t *testing.T) {
	a := linkApp(t)
	a.prs[0].Checks[0].URL = "https://example.org/external"
	check := func(want string) {
		t.Helper()
		got, _ := a.currentLink()
		if want != "" {
			want = "https://github.com/team/project/" + want
		}
		if got.url != want {
			t.Fatalf("got %q want %q", got.url, want)
		}
	}
	check("pull/1")
	a.openTab(checksTab)
	check("actions/runs/11/job/1")
	a.moveCheckJob('}')
	check("actions/runs/11/job/2")
	a.openJobLog()
	a.jobLog.targets = append(a.jobLog.targets, review.CIFailure{PRNumber: 1, Check: review.Check{JobID: 33, RunID: 11}})
	a.handleJobLogKey(']')
	check("actions/runs/11/job/33")
	a.handleJobLogKey(27)
	check("")
	a.showChecks(replayPane)
	check("actions/runs/11")
	a.runReplaced = true
	check("")
	a.focusList()
	check("pull/1")
	a.prReplaced = true
	check("")
	a.prReplaced = false
	t.Setenv("GH_HOST", "account:secret@example.org")
	check("")
	a.View.Source = "demo"
	check("")
}

func TestURLCommandsUseSystemHelpers(t *testing.T) {
	a := linkApp(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	path := filepath.Join(dir, "result")
	t.Setenv("RESULT", path)
	for _, helper := range []string{"open", "xdg-open", "pbcopy", "wl-copy", "xsel", "xclip"} {
		script := "#!/bin/sh\n/bin/cat > \"$RESULT\"\n"
		if strings.Contains(helper, "open") {
			script = "#!/bin/sh\nprintf %s \"$1\" > \"$RESULT\"\n"
		}
		if err := os.WriteFile(filepath.Join(dir, helper), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	loop := newEventLoop(a, nil, nil, nil)
	for _, keys := range []string{"o", "y", ":open\r", ":copy\r"} {
		for _, key := range keys {
			a.handleKey(ctx, key, nil, nil, nil)
		}
		if a.linkResult == nil {
			t.Fatalf("no operation for %q", keys)
		}
		a.selected = 2
		if loop.next(ctx, nil, nil) || a.linkResult != nil {
			t.Fatal("link result missing")
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != "https://github.com/team/project/pull/1" || !strings.Contains(a.status.en, "#1") {
			t.Fatalf("wrong target: %q %v %v", data, err, a.status)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		a.selected = 1
	}
	for _, platform := range []string{"linux", "darwin"} {
		for _, key := range []rune{'o', 'y'} {
			got := performLink(ctx, key, githubLink{"https://github.com/team/project/pull/2", "#2"}, platform)
			if !strings.Contains(got.en, "#2") {
				t.Fatalf("%s: %v", platform, got)
			}
		}
	}
	t.Setenv("PATH", t.TempDir())
	if got := performLink(ctx, 'y', githubLink{}, "linux"); !strings.Contains(got.en, "failed") {
		t.Fatal(got)
	}
}

func TestPartialLinkAndResetCommandsOnlyComplete(t *testing.T) {
	a := linkApp(t)
	for query, want := range map[string]string{"ope": "open", "cop": "copy", "rese": "reset"} {
		a.openPrompt(commandPrompt, query)
		if _, run := a.commandKey('\r'); run || string(a.input) != want {
			t.Fatalf("%s executed early", query)
		}
	}
}
