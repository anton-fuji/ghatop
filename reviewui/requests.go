package reviewui

import (
	"context"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

type fetchResult struct {
	agents              map[int]string
	routeErr            error
	prs                 []review.PR
	err                 error
	automatic           bool
	fullFetch, fullNext bool
}

type editResult struct {
	base, next review.View
	err        error
}

func (l *eventLoop) refresh(ctx context.Context, automatic bool) {
	a := l.app
	if a.loading || a.poll.limited(time.Now()) {
		return
	}
	a.loading = true
	a.poll.next = time.Time{}
	view := a.View
	l.fetchedLocale = view.Locale
	previous := a.prs
	// Refresh all metadata periodically even if GitHub timestamps did not change.
	lightweight := automatic && view.Source == "github" && a.Sources["github"] == nil &&
		len(previous) > 0 && !l.fullNext && time.Since(l.lastFullFetch) < 5*time.Minute
	autoRoute := a.Agent == "auto"
	go func() {
		requestCtx, stop := context.WithTimeout(ctx, 2*time.Minute)
		defer stop()
		var prs []review.PR
		var err error
		var fullNext bool
		if lightweight {
			prs, fullNext, err = review.RefreshGitHub(requestCtx, view, previous)
		} else {
			prs, err = l.source(requestCtx, view)
		}
		result := fetchResult{prs: prs, err: err, automatic: automatic, fullFetch: !lightweight, fullNext: fullNext}
		if err == nil && autoRoute {
			discovery, cancel := context.WithTimeout(requestCtx, 4*time.Second)
			defer cancel()
			result.agents, result.routeErr = review.DiscoverAgents(discovery, view.Repo, prs)
		}
		l.fetched <- result
	}()
}

func (l *eventLoop) edit(ctx context.Context, request string) {
	a := l.app
	a.editing = true
	view, backend := a.View, a.AI
	target := "list"
	if a.detailFocus {
		target = "detail"
	}
	go func() {
		requestCtx, stop := context.WithTimeout(ctx, 90*time.Second)
		defer stop()
		next, err := review.Edit(requestCtx, backend, request, view, target)
		l.edited <- editResult{view, next, err}
	}()
}

func (l *eventLoop) acceptRefresh(ctx context.Context, result fetchResult) {
	a := l.app
	a.loading = false
	a.refreshFailed = result.err != nil
	a.poll.finish(time.Now(), a.pollInterval(), result.err)
	if a.poll.limited(time.Now()) {
		l.page.cancel()
	}
	if result.err != nil {
		l.fullNext = true
		cause := strings.TrimPrefix(result.err.Error(), "gh: ")
		a.status = message{"r 再試行 · " + cause, "r Retry · " + cause}
		return
	}
	l.fullNext = result.fullNext
	if result.fullFetch {
		l.lastFullFetch = time.Now()
	}
	if a.applyRefresh(result, l.page.pending) {
		l.page.cancel()
	}
	if a.Agent == "" {
		return
	}
	if a.Agent == "auto" {
		a.updateRoutes(result)
	}
	a.resumeManual()
	if a.WatchCI > 0 {
		a.queueRoutes(a.notifications.NewlyFailed(a.prs), false)
	}
	a.dispatchRoute(ctx, l.delivered)
}
