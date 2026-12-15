package reviewui

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Exercise the real event loop for an hour with a simulated clock and no network.
func TestAdaptiveHour(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		start := time.Now()
		var calls []time.Duration
		source := func(context.Context, review.View) ([]review.PR, error) {
			calls = append(calls, time.Since(start))
			return nil, nil
		}
		a := app{Options: Options{View: review.View{Source: "github", Locale: "en"}, Adaptive: true, RefreshInterval: 30 * time.Second, Sources: map[string]review.Source{"github": source}}}
		events := make(chan term.Event)
		loop := newEventLoop(&a, source, events, nil)
		done := make(chan error, 1)
		go func() {
			done <- loop.run(ctx, func() (int, int, error) { return 84, 20, nil }, func(*screen.Canvas) error { return nil })
		}()
		time.Sleep(time.Hour)
		synctest.Wait()
		want := []time.Duration{0, 30, 60, 90, 120, 150, 270, 390, 510, 810, 1110, 1410, 1710}
		for i := range want {
			want[i] *= time.Second
		}
		if !slices.Equal(calls, want) || !a.poll.next.IsZero() {
			t.Errorf("calls %v; next %v", calls, a.poll.next)
		}
		events <- term.Event{Key: 'j'}
		time.Sleep(time.Second)
		synctest.Wait()
		if len(calls) != len(want)+1 || calls[len(calls)-1] != time.Hour {
			t.Errorf("resume: %v", calls)
		}
		events <- term.Event{Key: 'q'}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}

func TestAdaptivePriority(t *testing.T) {
	now := time.Now()
	a := app{Options: Options{View: review.View{Source: "github"}, Adaptive: true, RefreshInterval: 30 * time.Second}}
	a.runs.open = true
	a.syncState.input = now
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Status: "in_progress"}}})
	check := func(mode string, interval time.Duration) {
		t.Helper()
		if got, d := a.syncMode(now); got != mode || d != interval {
			t.Fatalf("want %s %s got %s %s", mode, interval, got, d)
		}
	}
	check("LIVE", 15*time.Second)
	a.quota.sampled = now
	a.quota.data.GraphQL = review.Quota{Limit: 100, Remaining: new(10), Reset: now.Add(time.Hour).Unix()}
	a.reconcileSync(now)
	check("SAVER", 5*time.Minute)
	if a.poll.next.Before(now.Add(5 * time.Minute)) {
		t.Fatal(a.poll.next)
	}
	a.quota.data.GraphQL.Reset = now.Unix()
	check("LIVE", 15*time.Second)
	a.setSync("10s")
	a.syncState.input = now.Add(-time.Hour)
	check("SYNC", 10*time.Second)
	a.setSync("toggle")
	check("MANUAL", 0)
	if a.poll.tick() != nil {
		t.Fatal("manual still polling")
	}
	a.setSync("toggle")
	check("SYNC", 10*time.Second)
	a.setSync("auto")
	check("PAUSED", 0)
	a.WatchCI = 35 * time.Second
	a.setSync("off")
	check("WATCH", 35*time.Second)
}

func TestHiddenPRPoll(t *testing.T) {
	a := app{Options: Options{View: review.View{Source: "github"}, Adaptive: true, RefreshInterval: 30 * time.Second}}
	src := func(context.Context, review.View) ([]review.PR, error) { return nil, nil }
	a.Sources = map[string]review.Source{"github": src}
	l := newEventLoop(&a, src, nil, nil)
	a.runs.open = true
	l.pollVisible(t.Context())
	if a.loading {
		t.Fatal("fetched hidden PRs")
	}
	l.input(t.Context(), term.Event{Key: '\t'})
	if !a.loading || a.runs.open {
		t.Fatal("missing first PR fetch")
	}
	l.acceptRefresh(t.Context(), <-l.fetched)
	a.openRunLog(review.Check{JobID: 1, RunID: 1})
	l.pollVisible(t.Context())
	if a.loading || !a.poll.next.IsZero() {
		t.Fatal("polled behind repository log")
	}
	a.WatchCI = 30 * time.Second
	l.pollVisible(t.Context())
	if !a.loading {
		t.Fatal("watch skipped PRs")
	}
	<-l.fetched
}

func TestPausedDisplaySleeps(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.View.Source = "github"
	a.View.Filter = review.All
	a.Adaptive, a.RefreshInterval = true, 30*time.Second
	now := time.Now()
	a.syncState.input = now.Add(-pauseAfter)
	a.lastRefresh = now.Add(-time.Minute)
	a.prs[0].Checks = []review.Check{{Name: "build", State: review.Pending, Outcome: "in_progress"}}
	a.frame()
	if !a.motion.active || a.freshnessTick(now) != nil {
		t.Fatal("paused spinner woke the screen")
	}
	a.runs.open = true
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Status: "in_progress", Started: now.Add(-time.Hour)}}})
	a.frame()
	if a.poll.tick() != nil || a.freshnessTick(now) != nil {
		t.Fatal("paused Actions timer")
	}
	a.syncState.input = now
	if a.freshnessTick(now) == nil {
		t.Fatal("clock did not resume")
	}
}

func TestOnlyVisibleRowsDriveClock(t *testing.T) {
	now := time.Now()
	s := runsState{open: true}
	rows := make([]review.RepositoryRun, 500)
	for i := range rows {
		rows[i] = review.RepositoryRun{ID: int64(i + 1), Status: "completed", Started: now.Add(-2 * time.Minute)}
	}
	rows[499].Status = "in_progress"
	s.Apply(actionsview.Result{Runs: rows})
	if d := s.clockDelay(now, 120, 28); d != time.Minute {
		t.Fatal(d)
	}
	if d := s.clockDelay(now, 32, 12); d != 0 {
		t.Fatal(d)
	}
	s.Select(499)
	if d := s.clockDelay(now, 32, 12); d != time.Second {
		t.Fatal(d)
	}
}

func TestWatchAndDisplayDeadlines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := time.Now()
		a := app{Options: Options{View: review.View{Source: "github"}, Adaptive: true, RefreshInterval: 30 * time.Second, WatchCI: 15 * time.Second}}
		a.syncState.input = now
		a.runs.open = true
		a.scheduleSync(now, nil)
		a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Status: "completed"}}})
		a.runs.OpenJobs()
		jobs := []review.RepositoryJob{{ID: 11, Name: "build", Status: "completed"}, {ID: 12, Name: "test", Status: "in_progress"}}
		a.acceptRuns(actionsview.Result{Jobs: jobs})
		a.runs.SetQuery("job:build")
		if _, d := a.displayMode(now); d >= 5*time.Minute {
			t.Fatal("filtered job is still running")
		}
		jobs[1].Status = "completed"
		a.acceptRuns(actionsview.Result{Jobs: jobs})
		display := a.watchDisplayTick(now)
		if display == nil {
			t.Fatal("no display deadline")
		}
		if got := (<-a.poll.tick()).Sub(now); got != 15*time.Second {
			t.Fatal(got)
		}
		if got := (<-display).Sub(now); got != 5*time.Minute {
			t.Fatal(got)
		}
		a.syncState.input = time.Now().Add(-pauseAfter)
		a.scheduleSync(time.Now(), nil)
		if a.watchDisplayTick(time.Now()) != nil || a.poll.tick() == nil {
			t.Fatal("only notifications should poll")
		}
		a.Adaptive, a.RefreshInterval = false, 0
		if a.watchDisplayTick(time.Now()) != nil {
			t.Fatal("manual display polled")
		}
		a.RefreshInterval = 10 * time.Second
		a.acceptRuns(actionsview.Result{Jobs: jobs})
		if got := (<-a.watchDisplayTick(time.Now())).Sub(a.runs.lastAttempt); got != 10*time.Second {
			t.Fatal("fixed interval ignored")
		}
	})
}

func TestSaverIdleInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var calls []time.Duration
		source := func(context.Context, review.View) ([]review.PR, error) {
			calls = append(calls, time.Since(start))
			return nil, nil
		}
		a := app{Options: Options{View: review.View{Source: "github"}, Adaptive: true, RefreshInterval: 30 * time.Second, Sources: map[string]review.Source{"github": source}}}
		a.quota.sampled = start
		a.quota.data.REST = review.Quota{Limit: 5000, Remaining: new(100), Reset: start.Add(time.Hour).Unix()}
		events := make(chan term.Event)
		loop := newEventLoop(&a, source, events, nil)
		done := make(chan error, 1)
		go func() {
			done <- loop.run(t.Context(), func() (int, int, error) { return 32, 12, nil }, func(*screen.Canvas) error { return nil })
		}()
		time.Sleep(185 * time.Second)
		events <- term.Event{Key: 'j'}
		time.Sleep(116 * time.Second)
		events <- term.Event{Key: 'r'}
		synctest.Wait()
		events <- term.Event{Key: 'q'}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if want := []time.Duration{0, 5 * time.Minute, 301 * time.Second}; !slices.Equal(calls, want) {
			t.Fatalf("fetches %v, want %v", calls, want)
		}
	})
}

func TestSaverActionsResume(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, watch := range []time.Duration{0, 15 * time.Second} {
		a := linkApp(t)
		a.Adaptive, a.RefreshInterval, a.WatchCI = true, 30*time.Second, watch
		now := time.Now()
		last := now.Add(-185 * time.Second)
		a.quota.sampled = last
		a.quota.data.GraphQL = review.Quota{Limit: 100, Remaining: new(10), Reset: now.Add(time.Hour).Unix()}
		a.runs.open, a.runs.lastAttempt = true, last
		a.syncState.input = last
		a.scheduleSync(last, nil)
		loop := newEventLoop(a, nil, nil, nil)
		due := a.poll.next
		loop.input(t.Context(), term.Event{Key: 'j'})
		if a.runs.pending != nil || a.poll.next != due {
			t.Fatalf("watch=%v, idle input started a request or moved the deadline", watch)
		}
		if watch == 0 {
			a.openRunLog(review.Check{RunID: 1, JobID: 4})
			a.poll.next = time.Time{}
			loop.input(t.Context(), term.Event{Key: 27})
			if !a.runs.open || a.poll.next != due {
				t.Fatal("leaving log did not restore the saver deadline")
			}
			a.syncState.input = now.Add(-pauseAfter)
			a.reconcileSync(now)
			if !a.poll.next.IsZero() {
				t.Fatal("not paused")
			}
			loop.input(t.Context(), term.Event{Key: 'j'})
			if a.poll.next != due {
				t.Fatal("lost saver deadline after pause")
			}
		}
		loop.input(t.Context(), term.Event{Key: 'r'})
		if a.runs.pending == nil {
			t.Fatal("SAVER blocked manual refresh")
		}
		a.acceptRuns(<-a.runs.pending)
	}
}
