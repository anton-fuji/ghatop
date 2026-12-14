package notification

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommandDestinationIsResolvedAndIsolated(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	app := func(path string) *Engine {
		t.Helper()
		var e Engine
		if _, err := e.OpenCommand("org/repo", "all", path); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { e.Close() })
		return &e
	}
	create := func() string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "agent")
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
			t.Fatal(err)
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			t.Fatal(err)
		}
		return resolved
	}
	pathA, pathB := create(), create()
	t.Setenv("PATH", filepath.Dir(pathA))
	a := app("agent")
	if a.command != pathA {
		t.Fatalf("wrong executable %q", a.command)
	}
	alias := filepath.Join(state, "alias")
	if err := os.Symlink(pathA, alias); err != nil {
		t.Fatal(err)
	}
	var duplicate Engine
	if _, err := duplicate.OpenCommand("org/repo", "all", alias); err == nil {
		duplicate.Close()
		t.Fatal("shared destination lock bypassed by symlink")
	}
	t.Setenv("PATH", filepath.Dir(pathB))
	b := app("agent")
	if a.command != pathA || b.command != pathB || a.store.path == b.store.path {
		t.Fatal("same name shared command identity")
	}
	var herdr Engine
	if err := herdr.Open("org/repo", "all", a.agent); err != nil {
		t.Fatal("command namespace clashes with Herdr", err)
	}
	defer herdr.Close()
	if _, err := duplicate.OpenCommand("org/repo", "all", "missing"); err == nil {
		duplicate.Close()
		t.Fatal("missing agent accepted")
	}
}
