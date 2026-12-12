package reviewui

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestEventLoopDemo(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	a := app{Options: Options{View: review.DefaultView()}, pages: make(map[pageKey]pageData)}
	source, err := review.ResolveSource("demo", nil)
	if err != nil {
		t.Fatal(err)
	}
	input := make(chan term.Event, 1)
	resize := make(chan os.Signal, 1)
	loop := newEventLoop(&a, source, input, resize)
	width := 120
	size := func() (int, int, error) { return width, 28, nil }
	// Advance the script only when the preceding operation has completed.
	// This exercises the real select loop without depending on worker timing.
	keys := []rune(" l4\r")
	draw := func(c *screen.Canvas) error {
		if a.loading || loop.page.result != nil {
			return nil
		}
		if len(keys) > 0 {
			input <- term.Event{Key: keys[0]}
			keys = keys[1:]
			return nil
		}
		if a.jobLog == nil || a.View.Locale != "en" || a.selected != 128 {
			t.Fatal("unexpected navigation state")
		}
		if pr, _ := a.selectedPR(); pr.Title != "Filter orders by status" {
			t.Errorf("stale demo data: %s", pr.Title)
		}
		data, ok := a.pages[a.jobLog.key()]
		if !ok || data.err != nil || len(data.log.Lines) == 0 {
			t.Fatal("log was not loaded")
		}
		if width == 120 {
			a.mouse.dragging = true
			width = 32
			resize <- nil
			return nil
		}
		if w, _ := c.Size(); w != 32 || a.mouse.dragging {
			t.Fatal("resize did not reset pointer and redraw")
		}
		input <- term.Event{Key: 'q'}
		return nil
	}
	if err := loop.run(ctx, size, draw); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() != nil || width != 32 {
		t.Fatal("script did not finish")
	}
}

func TestPageLoaderDiscardsLateResponseForSameKey(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	a := app{pages: make(map[pageKey]pageData)}
	loop := newEventLoop(&a, nil, nil, nil)
	defer loop.page.cancel()
	key := pageKey{tab: filesTab, pr: 12}
	loop.page.start(ctx, key, func(req context.Context) pageData {
		<-req.Done()
		return pageData{err: errors.New("stale")}
	})
	stale := loop.page.result
	loop.page.start(ctx, key, func(context.Context) pageData {
		return pageData{files: []review.ChangedFile{{Filename: "current"}}}
	})
	select {
	case <-stale:
	case <-ctx.Done():
		t.Fatal("superseded request was not canceled")
	}
	if loop.next(ctx, nil, nil) || loop.page.result != nil {
		t.Fatal("replacement request did not finish")
	}
	if files := a.pages[key].files; len(files) != 1 || files[0].Filename != "current" {
		t.Fatalf("stale page: %v", files)
	}
}

func TestEventLoopRequests(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	a := app{Options: Options{View: review.DefaultView()}, selected: 7, prs: []review.PR{{Number: 7}}}
	calls := make(chan bool, 2)
	loop := newEventLoop(&a, func(context.Context, review.View) ([]review.PR, error) {
		calls <- true
		return nil, errors.New("offline")
	}, nil, nil)
	tick := make(chan time.Time, 1)
	tick <- time.Now()
	loop.next(ctx, tick, nil)
	loop.refresh(ctx, false)
	if !a.loading || loop.next(ctx, nil, nil) || a.loading || len(calls) != 1 || a.selected != 7 || !strings.Contains(a.status.en, "offline") {
		t.Fatal("refresh should coalesce and preserve the previous list on error")
	}
	loop.edit(ctx, "add reviewers")
	if !a.editing || loop.next(ctx, nil, nil) || a.editing || !slices.Contains(a.View.Details, review.Reviewers) {
		t.Fatal("local edit did not reach the active view")
	}
}

func TestEventLoopExit(t *testing.T) {
	events := make(chan term.Event)
	close(events)
	loop := newEventLoop(&app{}, nil, events, nil)
	if !loop.next(t.Context(), nil, nil) || !loop.input(t.Context(), term.Event{Key: 3}) {
		t.Fatal("EOF and Ctrl+C should both quit")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	loop.events = nil
	if !loop.next(ctx, nil, nil) {
		t.Fatal("context cancellation did not stop loop")
	}
}

func TestRunRejectsInvalidOptionsBeforeOpeningTerminal(t *testing.T) {
	opts := Options{View: review.DefaultView(), Agent: "test"}
	if err := Run(t.Context(), opts); err == nil || !strings.Contains(err.Error(), "--agent requires a GitHub view") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEventLoopReplayClock(t *testing.T) {
	a := mouseApp()
	a.showChecks(replayPane)
	key, load := a.pageRequest()
	a.pages = map[pageKey]pageData{key: load(t.Context())}
	loop := newEventLoop(a, nil, nil, nil)
	defer loop.stopReplay()
	a.replay.playing = true
	tick := loop.replayTick()
	if tick == nil || loop.replayTick() != tick {
		t.Fatal("playback should use a single clock")
	}
	a.helpOpen = true
	if loop.replayTick() != nil || loop.replayTimer != nil {
		t.Fatal("clock should stop while help is open")
	}
}
