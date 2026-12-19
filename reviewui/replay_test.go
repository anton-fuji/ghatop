package reviewui

import (
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func testReplayPage() pageData {
	return pageData{replay: review.Replay{Duration: time.Minute, Jobs: []review.ReplayJob{{Name: "test", Started: true, Finished: true, End: time.Minute}}}}
}

func TestReplayControlsAndRunIsolation(t *testing.T) {
	a := mouseApp()
	a.pages = map[pageKey]pageData{}
	key := func(k rune) {
		t.Helper()
		if a.handleKey(t.Context(), k, nil, nil) {
			t.Fatal("unexpected exit")
		}
	}
	key('g')
	key('r')
	if !a.inReplay() || a.canOpenJobLog() {
		t.Fatal("replay not active")
	}
	k, load := a.pageRequest()
	if k.tab != replayTab || load == nil {
		t.Fatal("missing replay page")
	}
	a.pages[k] = testReplayPage()
	a.frame()
	duration := a.replayDuration()
	if duration == 0 || a.replay.track.Empty() {
		t.Fatal("no timeline")
	}
	key(' ')
	if !a.replay.playing || a.prefix != 0 {
		t.Fatal("Space was consumed as a leader")
	}
	now := time.Now()
	a.replay.last = now
	a.tickReplay(now.Add(500 * time.Millisecond))
	if a.replay.position <= 0 {
		t.Fatal("playhead did not move")
	}
	key(' ')
	if a.replay.playing {
		t.Fatal("pause")
	}
	key('G')
	if a.replay.position != duration {
		t.Fatal("jump to end")
	}
	key('h')
	if !a.inReplay() || a.replay.position >= duration {
		t.Fatal("backward seek")
	}
	key('g')
	key('g')
	if a.replay.position != 0 {
		t.Fatal("jump to beginning")
	}
	track := a.replay.track
	a.mouseKey(term.Mouse{Kind: term.MousePress, X: track.Max.X - 1, Y: track.Min.Y}, now)
	if a.replay.position != duration {
		t.Fatal("scrub end")
	}
	a.mouseKey(term.Mouse{Kind: term.MouseDrag, X: track.Min.X, Y: track.Min.Y}, now)
	if a.replay.position != 0 {
		t.Fatal("drag start")
	}
	a.prs[0].Checks = append(a.prs[0].Checks, review.Check{RunID: 22})
	key('l')
	key(']')
	next, _ := a.pageRequest()
	if next.run != 22 || a.replay.position != 0 || a.replay.playing {
		t.Fatal("replay state leaked across runs")
	}
	key(27)
	if a.checkView != summaryPane || !a.detailFocus {
		t.Fatal("expected Checks after Esc")
	}
}

func TestRefreshRetainsCompleteReplay(t *testing.T) {
	a := mouseApp()
	k := pageKey{pr: 1, tab: replayTab, run: 11}
	job := review.ReplayJob{Finished: true}
	a.pages = map[pageKey]pageData{k: {replay: review.Replay{Jobs: []review.ReplayJob{job}}}}
	a.invalidateChangedPages(a.prs, pageKey{})
	page, ok := a.pages[k]
	if !ok {
		t.Fatal("completed replay evicted")
	}
	page.replay.Jobs[0].Finished = false
	a.invalidateChangedPages(a.prs, pageKey{})
	if _, ok := a.pages[k]; ok {
		t.Fatal("running snapshot never refreshes")
	}
}
