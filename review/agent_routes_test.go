package review

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRouteWorktreeParsing(t *testing.T) {
	root := t.TempDir()
	paths := []string{"ok\npath", "one", "two", "prunable", "detached"}
	fields := []string{"branch refs/heads/a/b", "branch refs/heads/dup", "branch refs/heads/dup", "branch refs/heads/gone\x00prunable why", "detached"}
	list := ""
	for i, path := range paths {
		dir := filepath.Join(root, path)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		list += "worktree " + dir + "\x00HEAD 1234\x00" + fields[i] + "\x00\x00"
	}
	first, err := filepath.EvalSymlinks(filepath.Join(root, paths[0]))
	if err != nil {
		t.Fatal(err)
	}
	if got := worktreeBranches(list); !maps.Equal(got, map[string]string{first: "a/b"}) {
		t.Fatalf("invalid worktree mapping: %v", got)
	}
}

func TestRoutedFailuresRequireUniqueLiveWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	const repo = "team/project"
	base := t.TempDir()
	checkout := filepath.Join(base, "project")
	second := filepath.Join(checkout, "linked tree")
	sub := filepath.Join(second, "src")
	foreign := filepath.Join(checkout, "other")
	if err := os.Mkdir(checkout, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(checkout)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
	}
	git("init", "-q", "-b", "main")
	git("remote", "add", "origin", "git@github.com:Team/project.git")
	git("-c", "user.name=Tester", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "init")
	git("worktree", "add", "-q", "-b", "feat/ci", second)
	git("init", "-q", foreign)
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	const cli = `#!/bin/sh
case "$1" in
ls) [ "$2" = --json ] || exit 1; printf '%s' "$LIST" ;;
get) [ "$2 $3" = "--json t2" ] || exit 2; printf '%s' "$TARGET" ;;
send) [ "$2 $3 $4 $5" = "--json --if idle t2" ] || exit 3; printf '%s' "$6" > "$SENT" ;;
*) exit 4 ;;
esac
`
	if err := os.WriteFile(filepath.Join(base, "hc"), []byte(cli), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", base+string(os.PathListSeparator)+os.Getenv("PATH"))
	sent := filepath.Join(base, "sent")
	t.Setenv("SENT", sent)
	terminal := func(addr, dir string) map[string]string {
		return map[string]string{"address": addr, "cwd": dir, "agent": "codex", "state": "live"}
	}
	list := func(rows ...map[string]string) {
		data, err := json.Marshal(map[string]any{"terminals": rows})
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("LIST", string(data))
	}
	target := func(addr, dir, state string) {
		data, err := json.Marshal(map[string]any{"address": addr, "cwd": dir, "state": "live", "foreground": map[string]string{"name": "codex"}, "status": map[string]string{"app": "codex", "state": state}})
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("TARGET", string(data))
	}
	first, next := terminal("t1", checkout), terminal("t2", sub)
	dead, shell := terminal("t4", sub), terminal("t5", sub)
	dead["state"] = "finished"
	shell["agent"] = "shell"
	list(first, next, dead, shell, terminal("t3", foreign), terminal("remote/t9", sub))
	pr := PR{Number: 2, Head: "feat/ci", HeadOID: "abc", Checks: []Check{{Name: "test", RunID: 1, JobID: 4, State: Failing}}}
	prs := []PR{{Number: 1, Head: "main"}, pr, {Number: 3, Head: "feat/ci", CrossRepository: true}, {Number: 4, Head: "feat"}}
	got, err := DiscoverAgents(t.Context(), repo, prs)
	if err != nil || !maps.Equal(got, map[int]string{1: "t1", 2: "t2"}) {
		t.Fatalf("discovery: %v, %v", got, err)
	}
	if got, err := DiscoverAgents(t.Context(), "elsewhere/project", prs); err == nil || len(got) != 0 {
		t.Fatalf("unexpected cross-repository match: %v", got)
	}
	failures := CIFailures([]PR{pr})
	send := func() error { return SendRoutedFailures(t.Context(), "t2", repo, pr, failures) }
	reject := func(reason string) {
		t.Helper()
		if err := send(); err == nil {
			t.Fatalf("accepted %s", reason)
		}
		if _, err := os.Stat(sent); !os.IsNotExist(err) {
			t.Fatalf("sent report despite %s", reason)
		}
	}
	target("t2", sub, "idle")
	list(first, next, terminal("t3", second))
	reject("ambiguous agents")
	list(first, terminal("t3", second))
	reject("changed agent")
	list(first, next)
	target("t3", sub, "idle")
	reject("changed address")
	target("t2", "", "idle")
	reject("missing worktree")
	target("t2", checkout, "idle")
	reject("moved terminal")
	target("t2", sub, "working")
	if err := send(); !errors.Is(err, ErrAgentBusy) {
		t.Fatalf("busy error = %v", err)
	}
	target("t2", sub, "idle")
	failures[0].PRNumber = 1
	reject("mixed PRs")
	failures[0].PRNumber = 2
	failures[0].HeadOID = "123"
	reject("stale SHA")
	failures[0].HeadOID = pr.HeadOID
	if err := send(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sent); err != nil {
		t.Fatal(err)
	}
}
