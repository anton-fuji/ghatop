package main

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func doctorEnvironment(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("LC_ALL", "ja_JP.UTF-8")
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("COLORTERM", "truecolor")
	t.Setenv("GH_TOKEN", "secret")
	t.Setenv("DOCTOR_FIXTURE", dir)
	return dir
}

func doctorFake(t *testing.T, dir, name, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nset -eu\n"+script), 0700); err != nil {
		t.Fatal(err)
	}
}

func report(t *testing.T, args ...string) string {
	t.Helper()
	var s strings.Builder
	if err := runDoctor(&s, args); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"secret", "private-project", os.Getenv("DOCTOR_FIXTURE"), "\x1b"} {
		if strings.Contains(s.String(), bad) {
			t.Fatalf("sensitive report value: %q", s.String())
		}
	}
	return s.String()
}

func TestDoctorWithGitHubOrigin(t *testing.T) {
	dir := doctorEnvironment(t)
	doctorFake(t, dir, "git", `echo "https://secret@github.com/owner/private-project.git"`)
	doctorFake(t, dir, "hc", `echo bad > "$DOCTOR_FIXTURE/hc-called"`)
	doctorFake(t, dir, "gh", `
[ "$GH_PROMPT_DISABLED" = 1 ]
echo "$GH_TOKEN" >&2
case "$1 $2" in
  "auth status") echo secret ;;
  "pr list") [ "$3 $4" = "--repo owner/private-project" ];echo secret ;;
  "api rate_limit") echo '{"secret":"secret","resources":{"core":{"remaining":0,"limit":5000},"graphql":{"remaining":4012,"limit":5000}}}' ;;
  *) exit 2 ;;
esac
`)
	if err := os.Mkdir(filepath.Join(dir, "ghatop"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ghatop", "config.yaml"), []byte("mouse: false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got := report(t, "--lang", "en")
	for _, want := range []string{"diagnostics", "authenticated", "PR list accessible", "! REST quota", "0 / 5000", "4012 / 5000", "TrueColor", "disabled", "✓ Herdr"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "hc-called")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invoked hc")
	}
	if got := report(t, "--mouse=true"); !strings.Contains(got, "マウス") || strings.Contains(got, "無効") {
		t.Fatal(got)
	}
}

func TestDoctorMissingToolsAndInvalidConfig(t *testing.T) {
	dir := doctorEnvironment(t)
	t.Setenv("TERM", "dumb")
	if err := os.Mkdir(filepath.Join(dir, "ghatop"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ghatop", "config.yaml"), []byte("theme:\n  base: secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got := report(t)
	for _, want := range []string{"環境診断", "見つかりません", "gh をインストール", "TrueColor 未検出", "config.yaml", "不明", "任意"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}

func TestDoctorAuthAndRepoErrors(t *testing.T) {
	dir := doctorEnvironment(t)
	doctorFake(t, dir, "git", `echo bad > "$DOCTOR_FIXTURE/git-called"`)
	doctorFake(t, dir, "gh", `
echo secret
echo secret >&2
if [ "$1" = auth ];then exit "$AUTH"; fi
echo bad > "$DOCTOR_FIXTURE/network"
exit 1`)
	args := []string{"--repo", "owner/private-project", "--lang", "en"}
	t.Setenv("AUTH", "1")
	if got := report(t, args...); !strings.Contains(got, "gh auth status") || !strings.Contains(got, "not checked") {
		t.Fatal(got)
	}
	for _, name := range []string{"network", "git-called"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected %s", name)
		}
	}
	t.Setenv("AUTH", "0")
	if got := report(t, args...); !strings.Contains(got, "PR lookup failed") || !strings.Contains(got, "unavailable") {
		t.Fatal(got)
	}
}

func TestDoctorCLI(t *testing.T) {
	doctorEnvironment(t)
	if !errors.Is(run([]string{"doctor", "--help"}), flag.ErrHelp) {
		t.Fatal("doctor help unavailable")
	}
	for _, args := range [][]string{{"--repo", "secret"}, {"--lang", "secret"}, {"--mouse=secret"}, {"secret"}} {
		if err := run(append([]string{"doctor"}, args...)); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("unexpected argument diagnosis %v", err)
		}
	}
}
