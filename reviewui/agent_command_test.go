package reviewui

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestCommandAdapterDelivery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_STATE_HOME", dir)
	dest := filepath.Join(dir, "events")
	t.Setenv("DEST", dest)
	const executable = "adapter $(ignored)"
	const script = `#!/bin/sh
[ "$#" = 0 ] || exit 2
IFS= read -r report || exit 3
if IFS= read -r more; then exit 4; fi
[ "$RC" != 75 ] || exit 75
printf '%s\n' "$report" >> "$DEST"
exit "$RC"
`
	if err := os.WriteFile(filepath.Join(dir, executable), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	gitView := review.DefaultView()
	gitView.Source, gitView.Repo, gitView.Scope = "github", "team/project", "all"
	for _, opts := range []Options{
		{View: gitView, AgentCommand: executable, Agent: "auto"},
		{View: review.DefaultView(), AgentCommand: executable},
	} {
		if opts.validateCI() == nil {
			t.Fatal("invalid destination")
		}
	}
	start := func() (*app, *eventLoop) {
		a := &app{Options: Options{View: gitView, AgentCommand: executable, WatchCI: 15 * time.Second}}
		if err := a.validateCI(); err != nil {
			t.Fatal(err)
		}
		if err := a.openCIState(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { a.notifications.Close() })
		return a, newEventLoop(a, nil, nil, nil)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	finish := func(l *eventLoop) {
		t.Helper()
		select {
		case delivery := <-l.delivered:
			l.app.finishRoute(delivery)
			l.app.dispatchRoute(ctx, l.delivered)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	check := review.Check{
		Name: "lint\n$(no-shell)", State: review.Failing, Outcome: "FAILURE", RunID: 20, JobID: 101,
		URL: "https://github.com/team/project/actions/runs/20/job/101?private",
	}
	result := fetchResult{prs: []review.PR{{
		Number: 9, Title: "private title", HeadOID: strings.Repeat("a", 40), Checks: []review.Check{check},
	}}}
	a, l := start()
	l.acceptRefresh(ctx, result)
	if a.selected != 9 || strings.Contains(a.ciStatus.en, "Sending") {
		t.Fatal("did not establish baseline")
	}
	t.Setenv("RC", "75")
	a.manualCI(ctx, l.delivered)
	finish(l)
	if !a.notifications.HasRetry() {
		t.Fatalf("busy retry lost: %s", a.ciStatus.en)
	}
	if err := a.notifications.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RC", "0")
	a, l = start()
	l.acceptRefresh(ctx, result)
	finish(l)
	if !strings.Contains(a.ciStatus.en, "Sent 1 failed check") {
		t.Fatalf("restart did not resume manual queue: %s", a.ciStatus.en)
	}
	l.acceptRefresh(ctx, result)
	result.prs[0].Checks[0].JobID++
	t.Setenv("RC", "1")
	l.acceptRefresh(ctx, result)
	finish(l)
	if !strings.Contains(a.ciStatus.en, "unconfirmed") {
		t.Fatalf("ambiguous delivery repeated: %s", a.ciStatus.en)
	}
	l.acceptRefresh(ctx, result)
	if err := a.notifications.Close(); err != nil {
		t.Fatal(err)
	}
	a, l = start()
	l.acceptRefresh(ctx, result)
	if strings.Contains(a.ciStatus.en, "Sending") {
		t.Fatal("unexpected automatic redelivery")
	}
	data, err := os.ReadFile(dest)
	if err != nil || strings.Count(string(data), "\n") != 2 || strings.Contains(string(data), "private") {
		t.Fatalf("unexpected reports: %s %v", data, err)
	}
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var report struct {
			Repo     string
			Failures []struct {
				PR    int
				Job   string
				JobID int `json:"job_id"`
			}
		}
		if err := json.Unmarshal([]byte(line), &report); err != nil || report.Repo != gitView.Repo || len(report.Failures) != 1 || report.Failures[0].PR != 9 || report.Failures[0].Job != "lint $(no-shell)" || report.Failures[0].JobID != 101+i {
			t.Fatalf("bad report %q: %v", line, err)
		}
	}
}
