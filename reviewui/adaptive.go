package reviewui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

const (
	idleAfter  = 3 * time.Minute
	awayAfter  = 10 * time.Minute
	pauseAfter = 30 * time.Minute
)

type syncState struct {
	notice             message
	noticeUntil        time.Time
	input, runsUpdated time.Time
	interval           time.Duration // interval used to schedule the current deadline
	saved              time.Duration
	savedAdaptive      bool
	normal             time.Duration
}

func (a *app) lastSync() time.Time {
	if a.runs.open {
		return a.syncState.runsUpdated
	}
	return a.lastRefresh
}

func (a *app) viewingActions() bool {
	return a.runs.open || a.jobLog != nil && a.jobLog.repository
}

func (a *app) activeCI() bool {
	if a.viewingActions() {
		return a.runs.Running()
	}
	for _, p := range a.prs {
		for _, c := range p.Checks {
			if a.runningCheck(c) {
				return true
			}
		}
	}
	return false
}

func (a *app) lowQuota(now time.Time) bool {
	q := a.quota
	if q.sampled.IsZero() {
		return false
	}
	for _, v := range []review.Quota{q.data.REST, q.data.GraphQL} {
		if !v.Valid() || v.Reset > 0 && v.Reset <= now.Unix() || v.Reset <= 0 && now.Sub(q.sampled) >= quotaTTL {
			continue
		}
		if quotaLow(v) {
			return true
		}
	}
	return false
}

func (a *app) idleFor(now time.Time) time.Duration {
	if !a.Adaptive || a.syncState.input.IsZero() {
		return 0
	}
	return now.Sub(a.syncState.input)
}

func (a *app) syncMode(now time.Time) (string, time.Duration) {
	if a.WatchCI > 0 {
		return "WATCH", a.WatchCI
	}
	return a.displayMode(now)
}

// Notifications have their own cadence. Only the visible Actions list uses
// this policy while --watch-ci is running.
func (a *app) displayMode(now time.Time) (string, time.Duration) {
	d := a.RefreshInterval
	if d == 0 {
		return "MANUAL", 0
	}
	if !a.Adaptive {
		return "SYNC", d
	}
	idle := a.idleFor(now)
	switch {
	case idle >= pauseAfter:
		return "PAUSED", 0
	case a.lowQuota(now):
		return "SAVER", max(d, 5*time.Minute)
	case a.runs.open && a.runs.CompletedJobs():
		// Keep the pinned snapshot, but periodically check for an external rerun.
		return "SYNC", max(d, 5*time.Minute)
	case idle >= awayAfter:
		return "IDLE", max(d, 5*time.Minute)
	case idle >= idleAfter:
		return "IDLE", max(d, 2*time.Minute)
	case a.activeCI():
		return "LIVE", min(d, 15*time.Second)
	default:
		return "SYNC", d
	}
}

func (a *app) pollInterval() time.Duration {
	_, interval := a.syncMode(time.Now())
	return interval
}

func (a *app) setSync(value string) {
	value = strings.TrimSpace(value)
	defer func() {
		a.syncState.notice = a.status
		a.syncState.noticeUntil = time.Now().Add(3 * time.Second)
	}()
	if a.View.Source != "github" {
		a.status = message{"GitHub表示で利用できます", "Use a GitHub view"}
		return
	}
	if a.WatchCI > 0 {
		a.status = message{"--watch-ci で監視中 · 更新間隔は固定", "--watch-ci active · interval locked"}
		return
	}
	s := &a.syncState
	if s.normal == 0 {
		s.normal = 30 * time.Second
		if a.Adaptive && a.RefreshInterval > 0 {
			s.normal = a.RefreshInterval
		}
	}
	switch strings.ToLower(value) {
	case "off", "0", "toggle":
		if strings.EqualFold(value, "toggle") && a.RefreshInterval == 0 {
			a.RefreshInterval, a.Adaptive = s.saved, s.savedAdaptive
			if a.RefreshInterval == 0 {
				a.RefreshInterval, a.Adaptive = s.normal, true
			}
		} else if a.RefreshInterval > 0 {
			s.saved, s.savedAdaptive = a.RefreshInterval, a.Adaptive
			a.RefreshInterval, a.Adaptive = 0, false
		}
	case "auto":
		a.RefreshInterval, a.Adaptive = s.normal, true
	case "":
	default:
		interval, err := time.ParseDuration(value)
		if err != nil || interval < 5*time.Second {
			a.status = message{"更新間隔は5秒以上 · :sync 10s", "Minimum 5s · :sync 10s"}
			return
		}
		a.RefreshInterval, a.Adaptive = interval, false
	}
	now := time.Now()
	mode, d := a.syncMode(now)
	if value != "" {
		s.interval = d
		a.poll.next = time.Time{}
		if d > 0 {
			a.poll.next = now.Add(d)
		}
	}
	if d > 0 {
		mode = fmt.Sprintf("%s · %s", mode, d)
	}
	a.status = message{mode, mode}
}

// Wake for an idle transition even if a long poll interval is configured.
// This timer never issues a request itself.
func (a *app) idleTick(now time.Time) <-chan time.Time {
	if !a.Adaptive || a.syncState.input.IsZero() {
		return nil
	}
	idle := a.idleFor(now)
	for _, at := range [...]time.Duration{idleAfter, awayAfter, pauseAfter} {
		if idle < at {
			return time.After(at - idle)
		}
	}
	return nil
}

// Keep the original fetch time as the anchor. Drawing, navigation and quota
// samples must not keep postponing a scheduled refresh.
func (a *app) reconcileSync(now time.Time) {
	if !a.syncState.noticeUntil.IsZero() && !now.Before(a.syncState.noticeUntil) {
		if a.status == a.syncState.notice {
			a.status = message{}
		}
		a.syncState.noticeUntil = time.Time{}
	}
	_, d := a.syncMode(now)
	old := a.syncState.interval
	if d == old {
		return
	}
	a.syncState.interval = d
	if d == 0 {
		a.poll.next = time.Time{}
		return
	}
	if !a.poll.next.IsZero() && old > 0 && (a.poll.failures == 0 || d > old) {
		a.poll.next = a.poll.next.Add(d - old)
	}
}

// Resuming from idle or closing a log normally refreshes immediately.
// SAVER keeps its deadline, including after PAUSED cleared the timer.
func (a *app) resumeSync(now time.Time) {
	mode, d := a.displayMode(now)
	if d == 0 {
		return
	}
	a.syncState.interval = d
	if mode == "SAVER" {
		due := a.poll.lastAttempt.Add(d)
		if due.After(a.poll.next) {
			a.poll.next = due
		}
		return
	}
	a.poll.next = now
}

func (a *app) scheduleSync(now time.Time, err error) {
	_, d := a.syncMode(now)
	a.syncState.interval = d
	a.poll.finish(now, d, err)
}

// The watch timer belongs to PR notifications. This independent deadline
// cannot reset or delay it, even when a Jobs fetch is slow or fails.
func (a *app) watchDisplayTick(now time.Time) <-chan time.Time {
	s := &a.runs
	if a.WatchCI == 0 || !s.open || !a.canRefreshRuns(now) {
		return nil
	}
	_, d := a.displayMode(now)
	if d == 0 {
		return nil
	}
	deadline := s.lastAttempt.Add(d)
	if s.retryAfter.After(deadline) {
		deadline = s.retryAfter
	}
	return time.After(deadline.Sub(now))
}

// A CI watch needs the PR feed even on the Actions screen. Otherwise the
// visible list owns the deadline; reading a repository log needs neither list.
func (l *eventLoop) pollVisible(ctx context.Context) {
	a := l.app
	if a.WatchCI > 0 || !a.viewingActions() {
		a.poll.next = time.Time{}
		l.refresh(ctx, true)
	}
	if a.WatchCI > 0 {
		return
	}
	if a.runs.open {
		a.refreshRuns(ctx)
		a.poll.next = time.Time{}
		if a.runs.pending == nil && a.pollInterval() > 0 {
			a.poll.next = time.Now().Add(a.pollInterval())
		}
	} else if a.viewingActions() {
		a.poll.next = time.Time{}
	}
}
