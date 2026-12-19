package reviewui

import (
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/review"
)

func TestSyncCommandsInGitHubViews(t *testing.T) {
	for _, view := range []string{"prs", "runs", "jobs", "pr-log", "run-log"} {
		t.Run(view, func(t *testing.T) {
			a := mouseApp()
			a.View.Source = "github"
			a.RefreshInterval = 30 * time.Second
			switch view {
			case "runs", "jobs":
				a.runs.open = true
				a.runs.Apply(actionsview.Result{Runs: []review.RepositoryRun{{ID: 12, Name: "build"}}})
				if view == "jobs" {
					a.runs.OpenJobs()
					a.runs.Apply(actionsview.Result{Jobs: []review.RepositoryJob{{ID: 34, RunID: 12, Name: "check"}}})
				}
			case "pr-log", "run-log":
				a.openRunLog(review.Check{JobID: 34, RunID: 12})
				a.jobLog.repository = view == "run-log"
			}
			job := a.jobLog
			press := func(keys string) {
				t.Helper()
				for _, k := range keys {
					if a.handleKey(t.Context(), k, nil, nil) {
						t.Fatalf("%q quit unexpectedly", keys)
					}
				}
			}
			for _, tc := range []struct {
				keys string
				want time.Duration
			}{
				{":sync off\r", 0},
				{":sync 10s\r", 10 * time.Second},
				{" s", 0},
				{" s", 10 * time.Second},
				{":sync\r", 10 * time.Second},
				{":sync 1s\r", 10 * time.Second},
				{":sync off\x1b", 10 * time.Second},
				{"\x10sync 15s\r", 15 * time.Second},
			} {
				press(tc.keys)
				if got := a.pollInterval(); got != tc.want || a.prompt != noPrompt || a.prefix != 0 {
					t.Fatalf("%q: interval=%v want=%v prompt=%d prefix=%q", tc.keys, got, tc.want, a.prompt, a.prefix)
				}
			}
			press(":syn\r")
			if a.prompt != commandPrompt || string(a.input) != "sync" {
				t.Fatalf("partial command: %q", a.input)
			}
			press(" auto\r")
			if !a.Adaptive || a.prompt != noPrompt || a.jobLog != job || a.runs.open != (view == "runs" || view == "jobs") || (a.runs.Parent() != nil) != (view == "jobs") {
				t.Fatalf("sync auto changed the view or failed: %v", a.status)
			}
			press("?/sync")
			var help string
			for _, row := range a.helpRows(60) {
				help += row.keys
			}
			if !strings.Contains(help, ":sync off") || !strings.Contains(help, ":sync auto") {
				t.Fatal(help)
			}
		})
	}
}

func TestSyncShortcutRespectsInputModes(t *testing.T) {
	a := mouseApp()
	a.View.Source = "github"
	a.RefreshInterval = 30 * time.Second
	press := func(keys string) {
		t.Helper()
		for _, key := range keys {
			if a.handleKey(t.Context(), key, nil, nil) {
				t.Fatalf("unexpected quit: %q", keys)
			}
		}
		if a.pollInterval() != 30*time.Second || a.prefix != 0 {
			t.Fatalf("shortcut leaked: %q", keys)
		}
	}
	press("/foo s")
	if string(a.input) != "foo s" {
		t.Fatal(string(a.input))
	}
	press("\x1b")
	a.runs.open = true
	press("/foo s")
	if a.runs.Query != "foo s" {
		t.Fatal(a.runs.Query)
	}
	press("\x1b")
	a.runs.open = false
	a.detailFocus, a.tab, a.checkView = true, checksTab, replayPane
	press(" ")
	if !a.inReplay() {
		t.Fatal("space should remain a replay control")
	}
}
