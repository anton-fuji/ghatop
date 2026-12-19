package reviewui

import (
	"image"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type replayState struct {
	spaceTimeout <-chan time.Time
	position     time.Duration
	playing      bool
	top          int
	track        image.Rectangle
	scrubbing    bool
	last         time.Time
}

func (a *app) inReplay() bool {
	return a.tab == checksTab && a.checkView == replayPane && a.detailFocus && a.jobLog == nil && !a.titleOpen && !a.helpOpen && !a.quota.open && !a.runs.open && a.panel.kind == 0 && a.prompt == noPrompt
}

func (a *app) replayKey(w review.Workflow) pageKey {
	k := pageKey{tab: replayTab, pr: a.selected, run: w.RunID}
	if k.run == 0 {
		k.job = w.Name
	}
	return k
}

func (a *app) replayDuration() time.Duration {
	w, _, _ := a.currentWorkflow()
	return a.pages[a.replayKey(w)].replay.Duration
}

func (a *app) renderReplay(c *screen.Canvas, x, y, width, height int, w review.Workflow) {
	page, loaded := a.pages[a.replayKey(w)]
	var notice string
	switch {
	case a.runReplaced:
		notice = a.label(a.selectRunHint())
	case !loaded:
		notice = a.tr("実行時刻を取得中", "Loading job times")
	case page.err != nil:
		notice = a.retryHint() + a.tr(" · 時刻取得エラー", " · Timing unavailable")
	case len(page.replay.Jobs) == 0:
		notice = a.tr("ジョブの記録なし", "No jobs recorded")
	default:
		if a.replay.position >= page.replay.Duration {
			a.replay.position = page.replay.Duration
			a.replay.playing = false
		}
		a.drawReplay(c, x, y, width, height, page.replay)
		return
	}
	c.Text(x+2, y, width-4, notice, style(muted, base, false))
}

// A single playback traverses the snapshot in at most 30 seconds.
// Use wall time rather than frame counts to avoid slowing down during redraws.
func (a *app) tickReplay(now time.Time) {
	r := &a.replay
	duration := a.replayDuration()
	elapsed := now.Sub(r.last)
	r.last = now
	if elapsed <= 0 {
		return
	}
	speed := max(1, float64(duration)/float64(30*time.Second))
	r.position = min(duration, r.position+time.Duration(speed*float64(elapsed)))
	if r.position >= duration {
		r.playing = false
	}
}

// Space is immediate by default. Only explicitly configured PR shortcuts
// compete with playback. Never turn a playback keystroke into a CI send.
func (a *app) replaySpace(key rune) bool {
	if a.replay.spaceTimeout != nil {
		a.replay.spaceTimeout = nil
		if key == 27 {
			a.count = 0
			return true
		}
		if !a.pointerInput && a.bind.prs.keys[stroke{' ', key}] != 0 {
			a.prefix = ' '
			return false
		}
		a.finishReplaySpace()
	}
	if key != ' ' || a.prefix != 0 {
		return false
	}
	if !a.pointerInput {
		for s, action := range a.bind.prs.keys {
			if s.prefix == ' ' && action != 0 {
				a.replay.spaceTimeout = time.After(400 * time.Millisecond)
				return true
			}
		}
	}
	a.finishReplaySpace()
	return true
}

func (a *app) finishReplaySpace() {
	a.replay.spaceTimeout = nil
	a.count = 0
	if a.inReplay() {
		a.replayInput(' ')
	}
}

func (a *app) replayInput(key rune) bool {
	r := &a.replay
	switch key {
	case ' ':
		duration := a.replayDuration()
		if duration > 0 {
			if r.position >= duration {
				r.position = 0
			}
			r.playing = !r.playing
			r.last = time.Time{}
		}
	case 'h', 'l', term.Left, term.Right, term.Home, term.End:
		duration := a.replayDuration()
		step := max(time.Second, duration/100)
		r.playing = false
		switch key {
		case 'h', term.Left:
			r.position = max(0, r.position-step)
		case 'l', term.Right:
			r.position = min(duration, r.position+step)
		case term.Home:
			r.position = 0
		case term.End:
			r.position = duration
		}
	default:
		return false
	}
	return true
}

func (a *app) scrubReplay(x int) {
	r := &a.replay
	span := max(1, r.track.Dx()-1)
	offset := max(0, min(span, x-r.track.Min.X))
	r.position = time.Duration(float64(a.replayDuration()) * float64(offset) / float64(span))
	r.playing = false
}
