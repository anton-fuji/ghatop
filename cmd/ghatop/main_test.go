package main

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestSystemLanguage(t *testing.T) {
	for _, tc := range []struct {
		all, messages, lang, want string
	}{
		{"", "", "", "en"},
		{"", "", "ja_JP.UTF-8", "ja"},
		{"", "en_US.UTF-8", "ja_JP.UTF-8", "en"},
		{"ja", "en", "en", "ja"},
		{"C", "ja", "ja", "en"},
		{"", "", "ja-JP", "ja"},
		{"", "", "javanese", "en"},
	} {
		t.Setenv("LC_ALL", tc.all)
		t.Setenv("LC_MESSAGES", tc.messages)
		t.Setenv("LANG", tc.lang)
		if got := systemLanguage(); got != tc.want {
			t.Errorf("%+v: got %q", tc, got)
		}
	}
}

func TestLanguagePrecedence(t *testing.T) {
	dir := doctorEnvironment(t)
	if opts, err := parseArgs([]string{"--repo", "owner/repo"}); err != nil || opts.View.Locale != "ja" {
		t.Fatalf("locale from environment: %+v %v", opts.View, err)
	}
	if err := os.Mkdir(filepath.Join(dir, "ghatop"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userConfigPath(), []byte("lang: en\ndetails: [author, ci]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"prs", "--repo", "owner/repo"}, {"--repo", "owner/repo"}, {"github", "--repo", "owner/repo"}} {
		opts, err := parseArgs(args)
		if err != nil || opts.View.Locale != "en" || len(opts.View.Details) != 2 || opts.View.Details[0] != "author" {
			t.Fatalf("%v: config view %+v %v", args, opts.View, err)
		}
		opts, err = parseArgs(append(args, "--lang", "ja"))
		if err != nil || opts.View.Locale != "ja" {
			t.Fatalf("%v: override view %+v %v", args, opts.View, err)
		}
	}
	if !strings.Contains(report(t), "diagnostics") || !strings.Contains(report(t, "--lang", "ja"), "環境診断") {
		t.Fatal("doctor did not honor config and --lang")
	}
}

func TestThemeFlagsRemoved(t *testing.T) {
	doctorEnvironment(t)
	if strings.Contains(usage, "--theme") {
		t.Fatal("help still advertises theme flags")
	}
	for _, arg := range []string{"--theme=dark", "--theme-file=theme.yaml"} {
		if _, err := parseArgs([]string{"--repo", "owner/repo", arg}); err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
			t.Errorf("%s: expected an unknown flag error, got %v", arg, err)
		}
	}
}

func TestDemoAvailability(t *testing.T) {
	doctorEnvironment(t)
	opts, err := parseArgs([]string{"demo"})
	_, sourceErr := review.ResolveSource("demo", nil)
	if review.DemoEnabled {
		if err != nil || sourceErr != nil || !opts.View.IsDemo() || opts.RefreshInterval != 0 || opts.Adaptive {
			t.Fatalf("offline demo: %+v %v %v", opts, err, sourceErr)
		}
	} else if err == nil || !strings.Contains(err.Error(), "unknown command") || sourceErr == nil {
		t.Fatalf("unexpected demo support: %v %v", err, sourceErr)
	}
}

func TestBareFlagsOutsideGit(t *testing.T) {
	dir := doctorEnvironment(t)
	doctorFake(t, dir, "git", "echo 'fatal: not a git repository' >&2; exit 128")
	for lang, want := range map[string]string{"ja": "Gitリポジトリではありません", "en": "no Git repository found"} {
		err := run([]string{"--lang", lang, "--mouse=false"})
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(want)) || !strings.Contains(err.Error(), "--repo OWNER/REPO") || strings.Contains(err.Error(), "demo") || strings.Contains(err.Error(), "デモ") {
			t.Errorf("outside Git (%s): %v", lang, err)
		}
	}
	for _, args := range [][]string{{"--watch-ci", "15s"}, {"--agent", "auto"}, {"--scope", "requested"}, {"--refresh", "5s"}, {"github"}} {
		_, err := parseArgs(args)
		if err == nil || !strings.Contains(err.Error(), "--repo OWNER/REPO") {
			t.Errorf("%v: expected repo guidance, got %v", args, err)
		}
	}
}

func TestCLIHelpVersionAndRemovedOptions(t *testing.T) {
	dir := doctorEnvironment(t)
	doctorFake(t, dir, "git", "echo bad > \"$DOCTOR_FIXTURE/git-called\"")
	if err := run([]string{"--version"}); err != nil || version() == "" {
		t.Fatalf("version: %v", err)
	}
	if err := run([]string{"--help"}); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("help: %v", err)
	}
	for _, args := range [][]string{{"open", "view.json"}, {"demo", "--ai", "local"}, {"--save", "path"}, {"--repo="}, {"--lang", "bad"}} {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "git-called")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unexpected Git detection")
	}
}
