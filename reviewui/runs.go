package reviewui

import (
	"context"
	"fmt"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type runsResult struct {
	rows []review.RepositoryRun
	err  error
}

type runsState struct {
	open, initialized, failed bool
	rows                      []review.RepositoryRun
	index                     int
	pending                   <-chan runsResult
}

// Defer the empty-repository fallback while a startup prompt or help is in use.
func (a *app) openInitialRuns() bool {
	if a.runs.initialized || a.View.Source != "github" || a.Sources["github"] != nil || a.lastRefresh.IsZero() {
		return false
	}
	if a.View.Scope != "all" || len(a.prs) > 0 {
		a.runs.initialized = true
		return false
	}
	if a.prompt != noPrompt || a.helpOpen || a.quota.open {
		return false
	}
	a.runs.initialized, a.runs.open = true, true
	return true
}

func (a *app) refreshRuns(ctx context.Context) {
	s := &a.runs
	if a.View.Source != "github" || a.Sources["github"] != nil || s.pending != nil || a.poll.limited(time.Now()) {
		return
	}
	ch := make(chan runsResult, 1)
	s.pending = ch
	view := a.View
	go func() {
		req, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		rows, err := review.RecentRuns(req, view)
		ch <- runsResult{rows, err}
	}()
}

func (a *app) acceptRuns(result runsResult) {
	s := &a.runs
	s.pending = nil
	s.failed = result.err != nil
	if s.failed {
		a.poll.throttle(time.Now(), result.err)
		return
	}
	var id int64
	if s.index < len(s.rows) {
		id = s.rows[s.index].ID
	}
	s.rows, s.index = result.rows, 0
	for i, row := range s.rows {
		if row.ID == id {
			s.index = i
			break
		}
	}
}

func (a *app) runsKey(ctx context.Context, key rune) bool {
	s := &a.runs
	if key != 27 {
		key = a.normalKey(key)
	} else {
		a.prefix = 0
	}
	switch key {
	case 'q':
		return true
	case 27, 'h':
		s.open = false
	case 'r':
		a.refreshRuns(ctx)
	case 'o', 'y':
		a.startLink(ctx, key)
	default:
		s.index = max(0, min(len(s.rows)-1, s.index+scrollOffset(key, max(1, min(30, a.height-7)))))
	}
	return false
}

func (a *app) drawRuns(c *screen.Canvas) {
	s := &a.runs
	w, h := c.Size()
	width, height := min(100, w-2), min(max(7, len(s.rows)+4), h-3)
	x, y := a.popupPosition(c, width, height)
	count := len(s.rows)
	pos := ""
	if count > 0 {
		pos = fmt.Sprintf("%d/%d", s.index+1, count)
	}
	drawPopupFrame(c, x, y, width, height, "Actions "+pos, "")
	if count > 0 {
		row := s.rows[s.index]
		outcome := row.Conclusion
		if outcome == "" {
			outcome = row.Status
		}
		summary := outcome + " · " + row.Event
		if screen.TextWidth(summary) > width-4 {
			summary = outcome + " " + row.Event
			if screen.TextWidth(summary) > width-4 {
				summary = row.Event
			}
		}
		if row.Branch != "" && screen.TextWidth(summary)+5 <= width-4 {
			summary += " · " + row.Branch
		}
		if id := fmt.Sprintf(" · #%d", row.ID); screen.TextWidth(summary+id) <= width-4 {
			summary += id
		}
		c.Text(x+2, y+height-3, width-4, summary, style(ink, popupBG, true))
	}
	room := width - 4
	page := height - 4
	start := max(0, min(count-page, s.index-page/2))
	for i := start; i < min(count, start+page); i++ {
		row := s.rows[i]
		line := y + 1 + i - start
		a.mouse.add(x+1, line, width-2, 1, mouseTarget{run: i + 1})
		marker, fg := stateMark(row.State()), stateColor(row.State())
		if row.Conclusion == "skipped" || row.Conclusion == "cancelled" {
			marker, fg = "−", muted
		}
		selected := i == s.index
		bg := popupBG
		if selected {
			bg = selectionBG
			c.Fill(x+1, line, width-2, 1, style(ink, bg, false))
			c.Text(x+1, line, 1, "▎", style(link, bg, true))
		}
		c.Text(x+2, line, 1, marker, style(fg, bg, true))
		label := row.Name
		if label == "" {
			label = fmt.Sprintf("Run %d", row.ID)
		}
		if room >= 60 {
			c.Text(x+4, line, room-50, label, style(ink, bg, selected))
			c.Text(x+room-45, line, 16, row.Branch, style(link, bg, false))
			c.Text(x+room-28, line, 16, row.Event, style(muted, bg, false))
		} else {
			if room >= screen.TextWidth(label)+14 && row.Branch != "" {
				label += " · " + row.Branch
			}
			c.Text(x+4, line, room-9, label, style(ink, bg, selected))
		}
		stamp := row.Created.Local().Format("15:04")
		if room >= 60 {
			stamp = row.Created.Local().Format("01/02 15:04")
		}
		c.Text(x+2+room-len(stamp), line, len(stamp), stamp, style(muted, bg, false))
	}
	hint := "jk  r  o/y  Esc"
	if room >= 48 {
		hint = a.tr("jk 移動  r 更新  o 開く  y コピー  Esc 戻る", "jk Move  r Refresh  o Open  y Copy  Esc Back")
	}
	switch {
	case a.poll.limited(time.Now()):
		hint = a.limitNotice(room, time.Now())
	case s.pending != nil:
		hint = a.tr("取得中…  Esc", "Loading…  Esc")
	case s.failed:
		hint = a.tr("取得失敗  r 再試行  Esc", "Failed  r Retry  Esc")
	case count == 0:
		hint = a.tr("実行なし  r 更新  Esc", "No runs  r Refresh  Esc")
	}
	c.Text(x+2, y+height-2, room, hint, style(link, popupBG, true))
}
