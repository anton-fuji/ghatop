package reviewui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestPollScheduleBackoffAndRecovery(t *testing.T) {
	now := time.Now()
	var p pollSchedule
	for _, seconds := range []time.Duration{60, 120, 240, 300, 300} {
		p.finish(now, 30*time.Second, errors.New("HTTP 503"))
		if p.next.Sub(now) != seconds*time.Second || p.limited(now) {
			t.Fatalf("bad retry: %+v", p)
		}
		now = p.next
	}
	p.finish(now, 30*time.Second, nil)
	if p.failures != 0 || p.next.Sub(now) != 30*time.Second {
		t.Fatalf("recovery: %+v", p)
	}
	p.finish(now, time.Hour, errors.New("timeout"))
	if p.next.Sub(now) != time.Hour {
		t.Fatal("long polling interval was shortened")
	}
	for _, minutes := range []time.Duration{1, 2, 4, 8, 15, 15} {
		p.finish(now, 30*time.Second, errors.New("secondary rate limit"))
		if !p.limited(now) || p.deadline().Sub(now) != minutes*time.Minute {
			t.Fatalf("bad fallback: %+v", p)
		}
		now = p.deadline()
	}
	p.finish(now, 30*time.Second, nil)
	if p.limits != 0 || p.limited(now) {
		t.Fatal("limit counter not reset")
	}
}

func TestPollLimitBlocksManualAndDetailReads(t *testing.T) {
	for _, interval := range []time.Duration{0, 5 * time.Second} {
		a := mouseApp()
		a.View.Source = "github"
		a.RefreshInterval = interval
		a.openTab(conversationTab)
		a.pages = make(map[pageKey]pageData)
		loop := newEventLoop(a, nil, nil, nil)
		ctx := t.Context()
		now := time.Now()
		err := errors.New("HTTP 429\nRetry-After: 45")
		loop.acceptRefresh(ctx, fetchResult{err: err})
		if a.poll.limitedUntil.Before(now.Add(45*time.Second)) || a.poll.limitedUntil.After(time.Now().Add(45*time.Second)) {
			t.Fatal(a.poll)
		}
		if (interval == 0) != (a.poll.tick() == nil) {
			t.Fatal("unexpected polling mode")
		}
		loop.refresh(ctx, false)
		loop.refresh(ctx, true)
		loop.page.sync(ctx, a)
		if a.loading || loop.page.result != nil {
			t.Fatal("new request while rate limited")
		}
		key, _ := a.pageRequest()
		a.pages[key] = pageData{err: err}
		a.releaseLimit(a.poll.limitedUntil)
		if _, cached := a.pages[key]; cached != (interval == 0) {
			t.Fatal("unexpected page retry")
		}
	}
}

func TestRetryBypassAndDetailThrottle(t *testing.T) {
	a := mouseApp()
	a.View.Source = "github"
	a.WatchCI = 15 * time.Second
	a.pages = make(map[pageKey]pageData)
	ctx := t.Context()
	loop := newEventLoop(a, func(context.Context, review.View) ([]review.PR, error) { return nil, nil }, nil, nil)
	loop.acceptRefresh(ctx, fetchResult{err: errors.New("timeout")})
	if d := time.Until(a.poll.next); d < 29*time.Second || d > 30*time.Second {
		t.Fatalf("watch retry %s", d)
	}
	loop.refresh(ctx, false)
	if !a.loading {
		t.Fatal("r was blocked for a transport error")
	}
	result := <-loop.fetched
	ch := make(chan pageData, 1)
	ch <- pageData{err: errors.New("HTTP 429\nRetry-After: 90")}
	loop.page.result = ch
	loop.next(ctx, nil, nil)
	loop.acceptRefresh(ctx, result)
	if !a.poll.limited(time.Now()) || !a.poll.deadline().Equal(a.poll.limitedUntil) {
		t.Fatal("overlapping success canceled the API pause")
	}
}

func TestSyncHeaderModes(t *testing.T) {
	for _, lang := range []string{"ja", "en"} {
		a := mouseApp()
		a.View.Source = "github"
		a.View.Repo = "team/project"
		a.View.Locale = lang
		a.RefreshInterval = 30 * time.Second
		a.lastRefresh = time.Now()
		text := func() string {
			var s strings.Builder
			if err := screen.NewRenderer(&s).Draw(a.frame()); err != nil {
				t.Fatal(err)
			}
			return s.String()
		}
		a.poll.finish(time.Now(), a.pollInterval(), nil)
		if got := text(); !strings.Contains(got, "SYNC") || !strings.Contains(got, "╸") {
			t.Error(got)
		}
		loop := newEventLoop(a, nil, nil, nil)
		loop.acceptRefresh(t.Context(), fetchResult{err: errors.New("gh: HTTP 503")})
		a.width = 32
		if got := text(); !strings.Contains(got, "HTTP 503") || !strings.Contains(got, a.tr("r 再試行", "r Retry")) {
			t.Errorf("missing retry action: %s", got)
		}
		a.width = 120
		if !strings.Contains(text(), "RETRY") {
			t.Error("missing retry")
		}
		a.poll.finish(time.Now(), a.pollInterval(), errors.New("HTTP 429"))
		for _, width := range []int{120, 44, 32, 22} {
			a.width = width
			if got := text(); !strings.Contains(got, "API") || !strings.Contains(got, "?") || !strings.Contains(got, "!") {
				t.Fatalf("width %d: %s", width, got)
			}
		}
	}
}
