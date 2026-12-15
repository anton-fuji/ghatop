package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestGitHubRepoFromURL(t *testing.T) {
	for remote, want := range map[string]string{
		"https://github.com/OWNER/example.git":           "OWNER/example",
		"https://github.com:443/owner/example/":          "owner/example",
		"git@github.com:owner/example.git":               "owner/example",
		"ssh://git@github.com:22/owner/example.git":      "owner/example",
		"ssh://git@ssh.github.com:443/owner/example.git": "owner/example",
		"https://github.com.evil.invalid/owner/example":  "",
		"https://github.com@evil.invalid/owner/example":  "",
		"git@evil.invalid:owner/example.git":             "",
		"https://github.com/owner/example/issues":        "",
		"https://github.com/owner%2Fexample":             "",
		"https://github.com/owner/..":                    "",
		"https://github.com/owner/example?ref=main":      "",
		"https://github.com/owner/example.git#fragment":  "",
		"https://github.com/owner/example.git\nleaked":   "",
		"git@github.com:owner/example.git\nleaked":       "",
		"file:///owner/example.git":                      "",
	} {
		if got := gitHubRepoFromURL(remote); got != want {
			t.Errorf("gitHubRepoFromURL(%q) = %q, want %q", remote, got, want)
		}
	}
}

func TestCLIOriginAndRefreshDefaults(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", root)
	opts, err := parseArgs(nil)
	if !errors.Is(err, errOfferDemo) || opts.RememberView || opts.View.Source != "demo" || opts.RefreshInterval != 0 {
		t.Fatalf("outside Git: view=%+v refresh=%s error=%v", opts.View, opts.RefreshInterval, err)
	}
	if _, err := parseArgs([]string{"github"}); err == nil || !strings.Contains(err.Error(), "--repo OWNER/REPO") {
		t.Fatalf("GitHub mode outside Git: want actionable error, got %v", err)
	}
	gitCommand := func(args ...string) {
		t.Helper()
		if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s: %v", args, output, err)
		}
	}
	gitCommand("init", "-q")
	if _, err := parseArgs(nil); err == nil || !strings.Contains(err.Error(), "--repo OWNER/REPO") {
		t.Fatalf("Git repo without origin: want actionable error, got %v", err)
	}
	gitCommand("remote", "add", "origin", "https://github.com/owner/example.git")
	subdir := filepath.Join(root, "subdir")
	if err := os.Mkdir(subdir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(subdir)
	for _, tc := range []struct {
		args    []string
		repo    string
		scope   string
		refresh time.Duration
	}{
		{nil, "owner/example", "all", 30 * time.Second},
		{[]string{"--theme", "dark", "--lang", "ja"}, "owner/example", "all", 30 * time.Second},
		{[]string{"--scope", "requested"}, "owner/example", "requested", 30 * time.Second},
		{[]string{"--repo", "other/explicit", "--refresh", "9s"}, "other/explicit", "all", 9 * time.Second},
		{[]string{"github"}, "owner/example", "requested", 30 * time.Second},
		{[]string{"github", "--refresh", "0"}, "owner/example", "requested", 0},
		{[]string{"github", "--repo", "other/explicit", "--refresh", "9s"}, "other/explicit", "requested", 9 * time.Second},
	} {
		opts, err := parseArgs(tc.args)
		if err != nil || !opts.RememberView || opts.View.Source != "github" || opts.View.Repo != tc.repo || opts.View.Scope != tc.scope || opts.View.Filter != review.All ||
			opts.RefreshInterval != tc.refresh {
			t.Errorf("%v: view=%+v refresh=%s error=%v", tc.args, opts.View, opts.RefreshInterval, err)
		}
	}
	if _, err := parseArgs([]string{"github", "--repo="}); err == nil {
		t.Error("an explicitly empty --repo unexpectedly inferred the origin")
	}

	gitCommand("remote", "set-url", "origin", "https://example.com/owner/repo.git")
	if _, err := parseArgs(nil); err == nil || !strings.Contains(err.Error(), "not a supported GitHub URL") {
		t.Fatalf("unsupported origin: want actionable error, got %v", err)
	}
	opts, err = parseArgs([]string{"github", "--repo", "other/explicit"})
	if err != nil || opts.View.Repo != "other/explicit" {
		t.Fatalf("explicit repo with unsupported origin: view=%+v error=%v", opts.View, err)
	}
	opts, err = parseArgs([]string{"demo"})
	if err != nil || opts.View.Source != "demo" {
		t.Fatalf("demo with unsupported origin: view=%+v error=%v", opts.View, err)
	}
}

func TestStartupScreen(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, tc := range []struct {
		args   []string
		wantPR bool
	}{
		{nil, false},
		{[]string{"prs"}, true},
		{[]string{"--scope", "requested"}, true},
		{[]string{"github", "--scope", "all"}, true},
	} {
		opts, err := parseArgs(append(tc.args, "--repo", "owner/repo"))
		if err != nil || opts.StartOnPRs != tc.wantPR {
			t.Fatalf("%v: start on PRs=%v err=%v", tc.args, opts.StartOnPRs, err)
		}
	}
}
