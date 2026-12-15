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
	l.refresh(ctx, false)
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
	case <-logTimeout:
		a.finishLogChord()
	case <-ctx.Done():
		return true
	case <-a.freshnessTick(time.Now()):
	case theme := <-l.themes:
		l.applyTheme(theme)
	case <-l.resizes:
		a.cancelPointer()
	case now := <-replayTick:
		a.tickReplay(now)
	case <-refreshTick:
		l.refresh(ctx, true)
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
			a.openInitialRuns()
			if a.runs.open {
				a.refreshRuns(ctx)
			}
		}
	case err := <-a.runs.op.pending:
		a.finishOperation(ctx, err)
	case result := <-a.runs.pending:
		a.acceptRuns(result)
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
		key = a.mouseKey(event.Mouse, time.Now())
		if key == 0 {
			return false
		}
	} else {
		a.cancelPointer()
	}
	quit := a.handleKey(ctx, key, func(auto bool) { l.refresh(ctx, auto) }, l.delivered)
	if !quit && a.openInitialRuns() {
		a.refreshRuns(ctx)
	}
	return quit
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
