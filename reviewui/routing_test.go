package reviewui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/notification"
	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestDeliveryNoticeCombinesRecoveryAndMissingAgent(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := mouseApp()
	a.Agent = "auto"
	if err := a.openCIState(); err != nil {
		t.Fatal(err)
	}
	defer a.notifications.Close()
	a.updateRoutes(fetchResult{agents: map[int]string{1: "t1"}})
	a.queueRoutes(review.CIFailures(a.prs[1:]), false)
	a.recovered = []string{"#1"}
	if notice := a.deliveryNotice(); !strings.Contains(notice, "#1 CI recovered") || !strings.Contains(notice, "No unique agent") {
		t.Fatal(notice)
	}
	a.View.Locale = "ja"
	if notice := a.deliveryNotice(); !strings.Contains(notice, "#1 CI復旧") || !strings.Contains(notice, "未送信") {
		t.Fatal(notice)
	}
	if a.routeLabel(a.prs[0]) != "Codex t1" || a.routeLabel(a.prs[1]) != "宛先未確定" {
		t.Fatal("route labels")
	}
}

func TestSupersededLogReportsManualCancellation(t *testing.T) {
	for _, mode := range []string{"stale log", "busy retry"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			t.Setenv("XDG_STATE_HOME", dir)
			a := linkApp(t)
			a.AgentCommand = filepath.Join(dir, "adapter")
			if err := os.WriteFile(a.AgentCommand, []byte("#!/bin/sh\nexit 75\n"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := a.openCIState(); err != nil {
				t.Fatal(err)
			}
			defer a.notifications.Close()
			ctx := t.Context()
			loop := newEventLoop(a, nil, nil, nil)
			pr := review.PR{Number: 41, HeadOID: strings.Repeat("a", 40), Checks: []review.Check{
				{RunID: 101, JobID: 1001, Name: "test", State: review.Failing, Outcome: "failure"},
			}}
			loop.acceptRefresh(ctx, fetchResult{prs: []review.PR{pr}})
			a.openTab(checksTab)
			a.openJobLog()
			a.pages[a.jobLog.key()] = pageData{log: review.JobLog{FailedStep: "test"}}
			if mode == "busy retry" {
				a.manualCI(ctx, loop.delivered)
				select {
				case result := <-loop.delivered:
					a.finishRoute(result)
				case <-time.After(3 * time.Second):
					t.Fatal("missing busy result")
				}
				if !a.notifications.HasRetry() {
					t.Fatal("missing retry")
				}
			}
			pr.Checks = []review.Check{{RunID: 101, JobID: 1002, Name: "test", State: review.Passing, Outcome: "success"}}
			loop.acceptRefresh(ctx, fetchResult{automatic: true, prs: []review.PR{pr}})
			if mode == "stale log" {
				a.manualCI(ctx, loop.delivered)
			}
			if a.notifications.HasRetry() || a.jobLog.target().Check.JobID != 1001 {
				t.Fatal("stale retry retained or pinned log replaced")
			}
			for locale, want := range map[string]string{"ja": "#41 CI更新で対象外 · 未送信", "en": "#41 CI changed · not sent"} {
				a.View.Locale = locale
				if got := a.footerStatus(32); got != want {
					t.Errorf("got %q, want %q", got, want)
				}
			}
			a.recovered = []string{"#41"}
			a.View.Locale = "en"
			a.manualCI(ctx, loop.delivered)
			if got := a.footerStatus(32); got != "#41 CI recovered · not sent" {
				t.Errorf("duplicate or missing recovery: %q", got)
			}
		})
	}
}

func TestEventLoopManualRetry(t *testing.T) {
	// Limit PATH to the fixture so this test can never contact a real agent.
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("REPORTS", filepath.Join(dir, "reports"))
	const fixture = `#!/bin/sh
case "$1" in
get)
  printf '{"address":"t1","state":"live","status":{"app":"codex","state":"%s"},"foreground":{"name":"codex"}}\n' "$TEST_AGENT"
  ;;
send)
  [ "$2 $3 $4 $5" = "--json --if idle t1" ] || exit 1
  printf '%s\n' "$6" >> "$REPORTS"
  ;;
*) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "hc"), []byte(fixture), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	a := app{Options: Options{View: review.DefaultView(), Agent: "triage", WatchCI: 15 * time.Second}}
	a.View.Source, a.View.Repo, a.View.Scope = "github", "team/example", "all"
	if err := a.openCIState(); err != nil {
		t.Fatal(err)
	}
	defer a.notifications.Close()
	loop := newEventLoop(&a, nil, nil, nil)
	result := fetchResult{prs: []review.PR{{Number: 41, Checks: []review.Check{{Name: "test", State: review.Failing, RunID: 101, JobID: 1001}}}}}
	loop.acceptRefresh(ctx, result)
	if a.selected != 41 || strings.Contains(a.ciStatus.en, "Sending") {
		t.Fatal("first refresh must only establish the baseline")
	}
	t.Setenv("TEST_AGENT", "working")
	loop.input(ctx, term.Event{Key: ' '})
	loop.input(ctx, term.Event{Key: 'c'})
	// A freshness tick can wake the event loop before the fixture returns.
	waitForDelivery := func() {
		t.Helper()
		for strings.HasPrefix(a.ciStatus.en, "Sending") {
			if loop.next(ctx, nil, nil) {
				t.Fatalf("delivery interrupted: %v", ctx.Err())
			}
		}
	}
	waitForDelivery()
	if !a.notifications.HasRetry() || a.ciStatus.en != "Agent busy · delivery queued · triage" {
		t.Fatalf("manual failure was not queued: %s", a.ciStatus.en)
	}
	t.Setenv("TEST_AGENT", "idle")
	retry := make(chan time.Time, 1)
	retry <- time.Now()
	for a.notifications.HasRetry() {
		if loop.next(ctx, nil, retry) {
			t.Fatalf("retry interrupted: %v", ctx.Err())
		}
	}
	waitForDelivery()
	if a.notifications.HasRetry() {
		t.Fatal("retry did not finish")
	}
	loop.acceptRefresh(ctx, result)
	data, err := os.ReadFile(dir + "/reports")
	if err != nil || strings.Count(string(data), `"job_id":1001`) != 1 || a.ciStatus.en != "Sent 1 failed check · triage" {
		t.Fatalf("unexpected report: %s %s %v", data, a.ciStatus.en, err)
	}
}

func TestSkippedDeliveriesGroupedByPR(t *testing.T) {
	a := mouseApp()
	a.recovered = []string{"#41", "#42"}
	a.ciStatus = a.skippedNotice([]notification.Skip{
		{Reason: notification.ChecksChanged, PR: 42},
		{Reason: notification.ChecksChanged, PR: 41},
		{Reason: notification.ChecksChanged, PR: 42},
	})
	if got := a.deliveryNotice(); got != "#41, #42 CI recovered · not sent" {
		t.Fatal(got)
	}
	if events := a.activity.events; len(events) != 2 || events[0].pr != 42 || events[1].pr != 41 || events[1].label.en != "CI changed · not sent" {
		t.Fatal(events)
	}
	a.width = 32
	for _, locale := range []string{"en", "ja"} {
		a.View.Locale = locale
		got := a.deliveryNotice()
		if !strings.Contains(got, a.tr("未送信", "not sent")) || !strings.Contains(got, "#41") || !strings.Contains(got, "#42") || screen.TextWidth(got) > 28 {
			t.Fatal(got)
		}
	}
}
