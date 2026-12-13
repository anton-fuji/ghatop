package notification

import (
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestAbsentHistoryExpiresAcrossRestarts(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	now := time.Now()
	a := loadWatcher(t, "auto")
	a.NewlyFailed(nil)
	a.Queue(review.CIFailures(a.prs[:2]), false)
	a.takeRoutes()
	a.Finish(Result{Agent: "t1"})
	a.Finish(Result{Agent: "t2", Err: review.ErrAgentBusy})
	a.pruneHistory(nil, now)
	saveWatcher(t, a)

	b := loadWatcher(t, "auto")
	b.pruneHistory(nil, now.Add(retention-time.Second))
	if len(b.seen) != 2 || len(b.pinned) != 4 || len(b.history) != 2 {
		t.Fatal("transient absence prematurely dropped deduplication or pins")
	}
	b.pruneHistory(b.prs, now.Add(retention))
	if len(b.NewlyFailed(b.prs[:1])) != 0 {
		t.Fatal("reappearance caused duplicate delivery")
	}
	b.agents[2] = "other"
	if skip := b.Queue(b.NewlyFailed(b.prs[:2]), false); skip.Reason != PinnedElsewhere {
		t.Fatal("reappearance changed retry destination")
	}
	b.pruneHistory(nil, now.Add(retention))
	saveWatcher(t, b)
	c := loadWatcher(t, "auto")
	c.pruneHistory(nil, now.Add(2*retention))
	if len(c.seen)+len(c.pinned)+len(c.history)+len(c.store.absentSince) != 0 {
		t.Fatal("stale records survived retention")
	}
	saveWatcher(t, c)
	d := loadWatcher(t, "auto")
	if !d.baseline || len(d.seen)+len(d.pinned)+len(d.history)+len(d.store.absentSince) != 0 {
		t.Fatal("pruned records restored or baseline lost")
	}
}

func TestOutstandingReportsSurviveRetention(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	a.Queue(review.CIFailures(a.prs[:2]), true)
	a.takeRoutes()
	a.Finish(Result{Agent: "t2", Err: review.ErrAgentBusy})
	a.pinned["saved"] = "t3"
	a.store.pending = []savedReport{{ID: "saved", Agent: "t3"}}
	now := time.Now()
	for _, when := range []time.Time{now, now.Add(2 * retention)} {
		a.pruneHistory(nil, when)
		if len(a.store.absentSince) != 0 || len(a.pinned) != 5 || len(a.history) != 2 {
			t.Fatal("in-flight, retry or restored manual report marked stale")
		}
	}
}
