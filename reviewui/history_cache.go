package reviewui

import (
	"context"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

// History and Radar have separate render results, but use the exact same
// workflow snapshot. The demo has no run IDs, so include the workflow name.
func historyBase(pr int, w review.Workflow) pageKey {
	k := pageKey{tab: historyTab, pr: pr, run: w.RunID}
	if k.run == 0 {
		k.job = w.Name
	}
	return k
}

func (a *app) historyKey(w review.Workflow) pageKey {
	k := historyBase(a.selected, w)
	k.radar = a.radar
	return k
}

// Invalidate both views, even if the retry came from the log comparison.
// Never drop the original failure log or another run's cached results.
func (a *app) reloadHistory() {
	var key pageKey
	if v := a.jobLog; v != nil && v.original != nil {
		key = historyBase(v.original.pr.Number, v.original.workflow)
	} else {
		w, _, _ := a.currentWorkflow()
		key = historyBase(a.selected, w)
	}
	a.historyReload = key
	delete(a.pages, key)
	key.radar = true
	delete(a.pages, key)
}

// Snapshot all inputs on the event loop. No worker reads the mutable app or
// writes a cache entry; canceled requests cannot repopulate invalidated pages.
func (a *app) historyRequest(pr review.PR, w review.Workflow, radar bool, compare *jobLogView) func(context.Context) pageData {
	base := historyBase(pr.Number, w)
	cached := a.pages[base]
	view := a.View
	force := a.historyReload == base
	var current review.JobLog
	var check review.Check
	if compare != nil {
		check = compare.target().Check
		current = a.pages[compare.original.key()].log
	}
	return func(ctx context.Context) pageData {
		history, at := cached.history, cached.historyAt
		if force || at.IsZero() {
			load := review.LoadHistory
			if force {
				load = review.RefreshHistory
			}
			var err error
			history, err = load(ctx, view, pr, w)
			if err != nil {
				return pageData{err: err}
			}
			at = time.Now()
		}
		result := pageData{history: history, historyAt: at, historyBase: base}
		switch {
		case compare != nil:
			result.log, result.err = compareJobLog(ctx, view, check, current, history)
		case radar:
			enriched, err := history.WithPreviousAttempts(ctx, w)
			if err != nil {
				result.err = err
			} else {
				result.history = enriched
			}
		}
		return result
	}
}

// A successful listing can still be reused if a previous attempt or baseline
// log was unavailable. Only its own view should display the downstream error.
func (a *app) storePage(key pageKey, data pageData) {
	a.pages[key] = data
	if data.historyAt.IsZero() {
		return
	}
	base := data.historyBase
	if base == a.historyReload {
		a.historyReload = pageKey{}
	}
	if key == base {
		return
	}
	// A log can outlive its PR. Do not restore history invalidated by a refresh.
	if key.tab == failureDiffTab {
		pr, ok := a.selectedPR()
		if !ok || a.jobLog == nil || a.jobLog.original == nil {
			return
		}
		prev := a.jobLog.original.pr
		if pr.Number != prev.Number || pr.Head != prev.Head || pr.HeadOID != prev.HeadOID || !sameRunChecks(base.run, prev.Checks, pr.Checks) {
			return
		}
	}
	a.pages[base] = pageData{history: data.history, historyAt: data.historyAt, historyBase: base}
}
