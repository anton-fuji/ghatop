package reviewui

import (
	"context"
	"os"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Only the event loop mutates app state. Workers receive snapshots and return
// results through channels sized for the maximum number of in-flight requests.
type eventLoop struct {
	terminal      *term.Terminal
	themes        <-chan themeUpdate
	draw          func(*screen.Canvas) error
	app           *app
	source        review.Source
	events        <-chan term.Event
	resizes       <-chan os.Signal
	fetched       chan fetchResult
	delivered     chan deliveryResult
	fetchedLocale string
	lastFullFetch time.Time
	fullNext      bool
	page          pageLoader
	replayTimer   *time.Ticker
}

func newEventLoop(a *app, source review.Source, events <-chan term.Event, resizes <-chan os.Signal) *eventLoop {
	return &eventLoop{
		app: a, source: source, events: events, resizes: resizes,
		fetched:   make(chan fetchResult, 1),
		delivered: make(chan deliveryResult, maxParallelRoutes),
	}
}

func (l *eventLoop) run(ctx context.Context, size func() (int, int, error), draw func(*screen.Canvas) error) error {
	a := l.app
	l.draw = draw
	var manualTick <-chan time.Time
	if a.Agent != "" {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		manualTick = ticker.C
	}
	if a.WatchCI > 0 {
		a.ciStatus = message{"CI監視中 · " + a.Agent, "Watching CI · " + a.Agent}
	}
	defer l.page.cancel()
	defer l.stopReplay()
	a.syncState.input = time.Now()
	a.startRuns(ctx)
	defer a.runs.stop()
	// Agent sessions also reconcile any pending deliveries from a previous run.
	if !a.runs.open || a.Agent != "" || a.WatchCI > 0 {
		l.refresh(ctx, false)
	}
	for {
		if a.editor != nil {
			if err := l.runEditor(ctx); err != nil {
				return err
			}
		}
		if err := a.notifications.Err(); err != nil {
			return err
		}
		w, h, err := size()
		if err != nil {
			return err
		}
		a.width, a.height = w, h
		// Only the built-in demo has translated fixture titles.
		if a.View.Source == "demo" && a.Sources["demo"] == nil && l.fetchedLocale != a.View.Locale {
			l.refresh(ctx, true)
		}
		a.reconcileSync(time.Now())
		a.releaseLimit(time.Now())
		a.checkDetailRetry(time.Now())
		l.page.sync(ctx, a)
		if err := l.draw(a.frame()); err != nil {
			return err
		}
		if l.next(ctx, a.poll.tick(), manualTick) {
			return nil
		}
	}
}

// next waits for one event and reports whether to close the view.
func (l *eventLoop) next(ctx context.Context, refreshTick, manualTick <-chan time.Time) bool {
	a := l.app
	replayTick := l.replayTick()
	var logTimeout <-chan time.Time
	if a.jobLog != nil {
		logTimeout = a.jobLog.timeout
	}
	if !a.notifications.HasRetry() {
		manualTick = nil
	}
	select {
	case <-a.replay.spaceTimeout:
		a.finishReplaySpace()
	case <-logTimeout:
		a.finishLogChord()
	case <-ctx.Done():
		return true
	case <-a.freshnessTick(time.Now()):
	case <-a.idleTick(time.Now()):
	case theme := <-l.themes:
		l.applyTheme(theme)
	case <-l.resizes:
		a.cancelPointer()
	case now := <-replayTick:
		a.tickReplay(now)
	case <-a.watchDisplayTick(time.Now()):
		// Recheck at idle boundaries before fetching.
		now := time.Now()
		if _, d := a.displayMode(now); d > 0 && !now.Before(a.runs.lastAttempt.Add(d)) {
			a.refreshRuns(ctx)
		}
	case <-refreshTick:
		now := time.Now()
		// An idle boundary and a poll can become due simultaneously.
		if a.Adaptive {
			a.reconcileSync(now)
			if a.poll.next.IsZero() || now.Before(a.poll.deadline()) {
				break
			}
		}
		l.pollVisible(ctx)
	case <-manualTick:
		a.notifications.Retry()
		a.dispatchRoute(ctx, l.delivered)
	case result := <-l.delivered:
		a.finishRoute(result)
		a.dispatchRoute(ctx, l.delivered)
	case result := <-l.fetched:
		l.acceptRefresh(ctx, result)
		if result.err == nil && a.View.Source == "github" && a.Sources["github"] == nil {
			a.requestQuota(ctx, false)
		}
	case err := <-a.runs.op.pending:
		a.finishOperation(ctx, err)
	case result := <-a.runs.pending:
		a.acceptRuns(result)
		if a.runs.Err == nil {
			a.requestQuota(ctx, false)
		}
	case result := <-a.quota.pending:
		a.acceptQuota(result)
	case notice := <-a.linkResult:
		a.status = notice
		a.linkResult = nil
	case data := <-l.page.result:
		a.finishPage(l.page.pending, data, time.Now())
		l.page.cancel()
	case event, ok := <-l.events:
		return !ok || l.input(ctx, event)
	}
	return false
}

func (a *app) cancelPointer() {
	a.mouse.cancel()
	a.replay.scrubbing = false
}

func (l *eventLoop) input(ctx context.Context, event term.Event) bool {
	a := l.app
	now := time.Now()
	idle := a.idleFor(now) >= idleAfter
	a.syncState.input = now
	wasRuns, wasActions := a.runs.open, a.viewingActions()
	if l.handleInput(ctx, event) {
		return true
	}
	if a.WatchCI > 0 && idle && wasRuns && a.runs.open && a.RefreshInterval > 0 && !a.lowQuota(now) {
		a.refreshRuns(ctx)
	}
	if a.View.Source != "github" || a.WatchCI > 0 {
		return false
	}
	switch {
	case wasActions && !a.viewingActions():
		// PRs are loaded lazily when starting on Actions.
		a.poll.next = time.Time{}
		if !a.poll.limited(now) {
			l.refresh(ctx, false)
		} else if a.pollInterval() > 0 {
			a.poll.next = a.poll.limitedUntil
		}
	case wasRuns && !a.runs.open:
		a.poll.next = time.Time{}
	case !wasRuns && a.runs.open, idle && !a.loading:
		if a.runs.pending == nil {
			a.resumeSync(now)
		}
	}
	return false
}

func (l *eventLoop) handleInput(ctx context.Context, event term.Event) bool {
	a := l.app
	if event.Mouse.Kind != 0 || event.Paste != "" || event.PasteRejected {
		a.replay.spaceTimeout = nil
	}
	if event.Paste != "" || event.PasteRejected {
		a.cancelPointer()
		a.paste(event)
		return false
	}
	key := event.Key
	if key == 3 {
		return true
	}
	if event.Mouse.Kind != 0 {
		if (a.prefix != 0 || a.count != 0) && event.Mouse.Kind == term.MousePress {
			a.count, a.prefix = 0, 0
			return false
		}
		a.count = 0
		key = a.mouseKey(event.Mouse, time.Now())
		a.pointerInput = true
		defer func() { a.pointerInput = false }()
		if key == 0 {
			return false
		}
	} else {
		a.cancelPointer()
	}
	return a.handleKey(ctx, key, func(auto bool) { l.refresh(ctx, auto) }, l.delivered)
}

func (l *eventLoop) stopReplay() {
	if l.replayTimer != nil {
		l.replayTimer.Stop()
		l.replayTimer = nil
	}
}

func (l *eventLoop) replayTick() <-chan time.Time {
	a := l.app
	if !a.inReplay() || !a.replay.playing || a.replayDuration() <= 0 {
		l.stopReplay()
		return nil
	}
	if l.replayTimer == nil {
		l.replayTimer = time.NewTicker(80 * time.Millisecond)
		a.replay.last = time.Now()
	}
	return l.replayTimer.C
}
