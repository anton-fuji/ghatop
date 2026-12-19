package reviewui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/review"
)

func TestSyncHeaderPolicyAndTransport(t *testing.T) {
	for _, locale := range []string{"ja", "en"} {
		for _, width := range []int{22, 32, 44, 84, 120} {
			a := mouseApp()
			a.View.Source, a.View.Repo, a.View.Locale = "github", "team/project", locale
			a.width = width
			a.runs.open = true
			now := time.Now()
			check := func(want string) string {
				t.Helper()
				header, _, _ := strings.Cut(dashboardText(t, a), "\x1b[2;1H")
				if strings.Count(header, want) != 1 || !strings.Contains(header, "?") {
					t.Fatalf("%s/%d: want %s with help, got %q", locale, width, want, header)
				}
				return header
			}
			if got := check("MANUAL"); strings.Contains(got, "╸") {
				t.Fatal(got)
			}
			a.RefreshInterval = 30 * time.Second
			a.poll.finish(now, a.RefreshInterval, nil)
			if got := check("SYNC"); strings.Contains(got, "LIVE") {
				t.Fatal(got)
			}
			a.WatchCI = 15 * time.Second
			a.poll.finish(now, a.WatchCI, nil)
			if got := check("WATCH"); width == 120 && !strings.Contains(got, "╸") {
				t.Fatal(got)
			}
			a.runs.pending = make(chan actionsview.Result)
			check("FETCH")
			a.runs.pending = nil
			a.runs.Err = errors.New("HTTP 503")
			a.poll.finish(now, a.WatchCI, a.runs.Err)
			if width >= 32 {
				check("RETRY")
			} else {
				check("!")
			}
			a.poll.limitedUntil = now.Add(6 * time.Second)
			if width >= 32 {
				check("LIMIT")
			} else {
				check("!")
			}
		}
	}
}

func TestAdaptiveHeaderTransitions(t *testing.T) {
	for _, width := range []int{32, 120} {
		a := mouseApp()
		a.View.Source, a.View.Repo = "github", "team/project"
		a.width = width
		a.Adaptive = true
		a.RefreshInterval = 30 * time.Second
		now := time.Now()
		a.lastRefresh = now
		a.prs[0].Checks[0].State = review.Pending
		a.prs[0].Checks[0].Outcome = "IN_PROGRESS"
		check := func(mode string, d time.Duration) {
			t.Helper()
			a.scheduleSync(now, nil)
			header, _, _ := strings.Cut(dashboardText(t, a), "\x1b[2;1H")
			if strings.Count(header, mode) != 1 || (mode != "LIVE" && strings.Contains(header, "LIVE")) {
				t.Fatalf("%d: expected only %s in %q", width, mode, header)
			}
			if width >= 120 && d > 0 && (!strings.Contains(header, "╸") || !strings.Contains(header, countdown(d))) {
				t.Fatalf("missing timer in %q", header)
			}
			if d == 0 && strings.Contains(header, "╸") {
				t.Fatalf("inactive timer in %q", header)
			}
		}
		a.syncState.input = now
		check("LIVE", 15*time.Second)
		a.syncState.input = now.Add(-idleAfter)
		check("IDLE", 2*time.Minute)
		a.quota.sampled = now
		a.quota.data.REST = review.Quota{Remaining: new(10), Limit: 100}
		check("SAVER", 5*time.Minute)
		a.syncState.input = now.Add(-pauseAfter)
		check("PAUSED", 0)
	}
}

func TestRunLogHeaderOnlyShowsBackgroundWatchAndLimits(t *testing.T) {
	a := mouseApp()
	a.View.Source, a.View.Repo = "github", "team/project"
	a.RefreshInterval = 30 * time.Second
	a.openRunLog(review.Check{JobID: 8, RunID: 1})
	now := time.Now()
	a.lastRefresh = now
	a.poll.finish(now, a.RefreshInterval, nil)
	header := func() string {
		line, _, _ := strings.Cut(dashboardText(t, a), "\x1b[2;1H")
		return line
	}
	if got := header(); strings.Contains(got, "SYNC") || strings.Contains(got, "↻") {
		t.Fatal(got)
	}
	a.poll.limitedUntil = now.Add(time.Minute)
	if got := header(); !strings.Contains(got, "LIMIT") || strings.Contains(got, "↻") {
		t.Fatal(got)
	}
	a.poll.limitedUntil = time.Time{}
	a.WatchCI = time.Minute
	if got := header(); !strings.Contains(got, "WATCH") {
		t.Fatal(got)
	}
}
