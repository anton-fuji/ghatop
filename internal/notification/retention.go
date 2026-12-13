package notification

import (
	"strconv"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

const retention = 30 * 24 * time.Hour

// pruneHistory runs only after a successful PR fetch. Age from the first
// observed absence, so old v1 files and long-lived failures remain safe.
// A reappearance cancels expiry before anything can be forgotten.
func (e *Engine) pruneHistory(prs []review.PR, now time.Time) {
	if len(e.seen)+len(e.pinned)+len(e.history) == 0 {
		return
	}
	live := e.queuedIDs()
	for _, report := range e.store.pending {
		live[report.ID] = true
	}
	for _, f := range review.CIFailures(prs) {
		live[deliveryID(f)] = true
	}
	// PR keys use a distinct namespace from hexadecimal delivery IDs.
	for _, pr := range prs {
		live["#"+strconv.Itoa(pr.Number)] = true
	}
	for _, b := range e.active {
		live["#"+strconv.Itoa(b.number)] = true
	}
	for _, batches := range [][]batch{e.queue, e.retry} {
		for _, b := range batches {
			live["#"+strconv.Itoa(b.number)] = true
		}
	}
	absent := e.store.absentSince
	if absent == nil {
		absent = make(map[string]int64)
		e.store.absentSince = absent
	}
	cutoff := now.Add(-retention).Unix()
	expired := func(key string) bool {
		if live[key] {
			delete(absent, key)
			return false
		}
		since, ok := absent[key]
		if !ok {
			absent[key] = now.Unix()
			return false
		}
		if since > cutoff {
			return false
		}
		delete(absent, key)
		return true
	}
	for id := range e.seen {
		if expired(id) {
			delete(e.seen, id)
			delete(e.pinned, id)
		}
	}
	for id := range e.pinned {
		if _, seen := e.seen[id]; !seen && expired(id) {
			delete(e.pinned, id)
		}
	}
	for n := range e.history {
		if expired("#" + strconv.Itoa(n)) {
			delete(e.history, n)
		}
	}
}
