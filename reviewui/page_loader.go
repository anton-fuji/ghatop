package reviewui

import (
	"context"
	"time"
)

// Each request owns its result channel. Dropping it on cancellation prevents
// even a late response for the same PR and tab from replacing newer data.
type pageLoader struct {
	pending       pageKey
	historyReload pageKey
	result        <-chan pageData
	stop          context.CancelFunc
}

func (p *pageLoader) cancel() {
	if p.stop != nil {
		p.stop()
	}
	*p = pageLoader{}
}

func (p *pageLoader) sync(ctx context.Context, a *app) {
	if a.poll.limited(time.Now()) {
		p.cancel()
		return
	}
	key, fetch := a.pageRequest()
	if _, cached := a.pages[key]; fetch == nil || cached {
		p.cancel()
		return
	}
	if p.pending == key && p.stop != nil && p.historyReload == a.historyReload {
		return
	}
	p.start(ctx, key, fetch)
	p.historyReload = a.historyReload
}

func (p *pageLoader) start(ctx context.Context, key pageKey, fetch func(context.Context) pageData) {
	p.cancel()
	timeout := 15 * time.Second
	// Comparisons and history may span multiple runs and attempts.
	if key.tab == historyTab || key.tab == failureDiffTab {
		timeout = 45 * time.Second
	}
	request, stop := context.WithTimeout(ctx, timeout)
	result := make(chan pageData, 1)
	*p = pageLoader{pending: key, result: result, stop: stop}
	go func() {
		defer stop()
		result <- fetch(request)
	}()
}
