package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/reviewui"
)

func TestSyncPolicyPrecedence(t *testing.T) {
	dir := doctorEnvironment(t)
	if err := os.Mkdir(filepath.Join(dir, "ghatop"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		config   string
		args     []string
		adaptive bool
		interval time.Duration
	}{
		{"", nil, true, 30 * time.Second},
		{"sync: {mode: adaptive, interval: 1m}", nil, true, time.Minute},
		{"sync: {interval: 5s}", nil, true, 5 * time.Second},
		{"sync: {mode: fixed}", nil, false, 30 * time.Second},
		{"sync: {mode: fixed, interval: 45s}", nil, false, 45 * time.Second},
		{"sync: {mode: manual}", nil, false, 0},
		{"sync: {mode: manual}", []string{"--refresh", "30s"}, false, 30 * time.Second},
		{"sync: {mode: adaptive, interval: 10s}", []string{"--refresh=10s"}, false, 10 * time.Second},
		{"sync: {mode: fixed, interval: 45s}", []string{"--refresh=0"}, false, 0},
		{"sync: {mode: adaptive, interval: 45s}", []string{"--refresh=0"}, false, 0},
	} {
		if err := os.WriteFile(userConfigPath(), []byte(tc.config), 0600); err != nil {
			t.Fatal(err)
		}
		for _, prefix := range [][]string{nil, {"github"}, {"prs"}} {
			args := append(prefix, "--repo", "owner/repo")
			opts, err := parseArgs(append(args, tc.args...))
			if err != nil || opts.Adaptive != tc.adaptive || opts.RefreshInterval != tc.interval {
				t.Errorf("%q %v %v: adaptive=%t interval=%s err=%v", tc.config, prefix, tc.args, opts.Adaptive, opts.RefreshInterval, err)
			}
		}
		if !review.DemoEnabled {
			continue
		}
		opts, err := parseArgs([]string{"demo"})
		if err != nil || opts.Adaptive || opts.RefreshInterval != 0 {
			t.Fatalf("demo: adaptive=%t interval=%s err=%v", opts.Adaptive, opts.RefreshInterval, err)
		}
	}
}

func TestInvalidSyncConfig(t *testing.T) {
	dir := doctorEnvironment(t)
	if err := os.Mkdir(filepath.Join(dir, "ghatop"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"sync: auto", "sync: {mode: bogus}", "sync: {interval: fast}", "sync: {interval: 0s}", "sync: {mode: fixed, interval: 4s}", "sync: {mode: adaptive, interval: -1s}", "sync: {refresh: 1m}"} {
		if err := os.WriteFile(userConfigPath(), []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := parseArgs([]string{"--repo", "owner/repo"}); err == nil || !strings.Contains(err.Error(), userConfigPath()) {
			t.Errorf("%q: unexpected error %v", input, err)
		}
		if reviewui.InspectDisplay(userConfigPath(), nil).ConfigValid {
			t.Errorf("doctor accepted %q", input)
		}
	}
}
