package reviewui

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func preferenceApp(repo string) *app {
	v := review.DefaultView()
	v.Source, v.Repo, v.Scope = "github", repo, "all"
	return &app{Options: Options{View: v, RememberView: true}}
}

func TestPreferencesPerRepository(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := preferenceApp("Team/Project")
	save := a.restorePreferences()
	a.View.Filter, a.mouse.preferred = review.Pending, 66
	a.View.Locale, a.query = "en", "secret"
	save()

	b := preferenceApp("team/project")
	b.View.Scope = "requested"
	defer b.restorePreferences()()
	if b.View.Filter != review.Pending || b.mouse.preferred != 66 || b.View.Locale != "ja" || b.View.Scope != "requested" || b.query != "" {
		t.Fatalf("restored view %+v, width %d", b.View, b.mouse.preferred)
	}
	if b.mouse.split(84, 38) != 45 || b.mouse.split(120, 54) != 66 {
		t.Fatal("a narrow viewport lost the preferred width")
	}
	other := preferenceApp("team/other")
	other.restorePreferences()()
	if other.View.Filter != review.Failing || other.mouse.preferred != 0 {
		t.Fatal("unrelated repository inherited settings")
	}
	path := preferencePath(a.View.Repo)
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "{\"filter\":\"pending\",\"pane_width\":66}\n" {
		t.Fatalf("unexpected stored data %q, %v", data, err)
	}
}

func TestPreferencesDoNotAlterDemoOrExplicitView(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", root)
	for _, a := range []*app{preferenceApp("team/project"), {Options: Options{View: review.DefaultView(), RememberView: true}}} {
		if a.View.Source == "github" {
			a.RememberView = false
		}
		save := a.restorePreferences()
		a.View.Filter = review.All
		save()
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected state %v, %v", entries, err)
	}
}

func TestPreferencesIgnoreInvalidState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", "relative")
	a := preferenceApp("team/project")
	path := preferencePath(a.View.Repo)
	if filepath.Dir(path) != filepath.Join(home, ".local", "state", "ghatop", "views") {
		t.Fatalf("unexpected path %s", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"{", `{"filter":"unknown","pane_width":-4}`} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		a.restorePreferences()()
		if a.View.Filter != review.Failing || a.mouse.preferred != 0 {
			t.Fatal("invalid state changed defaults")
		}
	}
}

func TestConcurrentViewsKeepIndependentChanges(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a, b := preferenceApp("team/project"), preferenceApp("team/project")
	saveA, saveB := a.restorePreferences(), b.restorePreferences()
	a.View.Filter = review.All
	b.mouse.preferred = 53
	saveA()
	saveB()
	c := preferenceApp("team/project")
	c.restorePreferences()()
	if c.View.Filter != review.All || c.mouse.preferred != 53 {
		t.Fatal("stale session overwrote independent changes")
	}
}

func TestSimultaneousPreferenceSaves(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	const repo = "team/project"
	a, b := preferenceApp(repo), preferenceApp(repo)
	saveA, saveB := a.restorePreferences(), b.restorePreferences()
	a.View.Filter = review.All
	b.mouse.preferred = 53
	start := make(chan struct{})
	var saves sync.WaitGroup
	for _, save := range []func(){saveA, saveB} {
		saves.Go(func() {
			<-start
			save()
		})
	}
	close(start)
	saves.Wait()
	c := preferenceApp(repo)
	c.restorePreferences()()
	if c.View.Filter != review.All || c.mouse.preferred != 53 {
		t.Fatalf("expected all,53; got %v,%v", c.View.Filter, c.mouse.preferred)
	}
}

func TestFilterChangePreservesOtherSessionWidthReset(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	const repo = "team/project"
	initial := preferenceApp(repo)
	save := initial.restorePreferences()
	initial.mouse.preferred = 53
	save()
	a, b := preferenceApp(repo), preferenceApp(repo)
	saveA, saveB := a.restorePreferences(), b.restorePreferences()
	a.mouse.preferred = 0
	saveA()
	b.View.Filter = review.Pending
	saveB()
	c := preferenceApp(repo)
	c.restorePreferences()()
	if c.View.Filter != review.Pending || c.mouse.preferred != 0 {
		t.Fatalf("expected pending,0; got %v,%v", c.View.Filter, c.mouse.preferred)
	}
}

func TestResetRestoresDefaultsOnNextLaunch(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := preferenceApp("team/repo")
	save := a.restorePreferences()
	a.View.Filter, a.mouse.preferred = review.Pending, 64
	save()
	b := preferenceApp("team/repo")
	save = b.restorePreferences()
	b.query = "not found"
	b.View.Locale = "en"
	b.Agent = "auto"
	b.prs = mouseApp().prs
	for _, k := range ":reset\r" {
		b.handleKey(t.Context(), k, nil, nil)
	}
	if b.View.Filter != review.All || b.query != "" || b.mouse.preferred != 0 || b.View.Locale != "en" || b.Agent != "auto" || b.selected != 1 || b.detailFocus {
		t.Fatal("reset did not restore only navigation preferences")
	}
	save()
	c := preferenceApp("team/repo")
	c.restorePreferences()()
	if c.View.Filter != review.All || c.mouse.preferred != 0 {
		t.Fatal("reset not persisted")
	}
}
