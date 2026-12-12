package reviewui

import (
	"context"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

type fetchResult struct {
	agents    map[int]string
	routeErr  error
	prs       []review.PR
	err       error
	automatic bool
}

type editResult struct {
	base, next review.View
	err        error
}

func (l *eventLoop) refresh(ctx context.Context, automatic bool) {
	a := l.app
	if a.loading {
		return
	}
	a.loading = true
	view := a.View
	l.fetchedLocale = view.Locale
	autoRoute := a.Agent == "auto"
	go func() {
		requestCtx, stop := context.WithTimeout(ctx, 2*time.Minute)
		defer stop()
		prs, err := l.source(requestCtx, view)
		result := fetchResult{prs: prs, err: err, automatic: automatic}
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
	if result.err != nil {
		a.status = message{"取得エラー · " + result.err.Error(), "Refresh failed · " + result.err.Error()}
		return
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
