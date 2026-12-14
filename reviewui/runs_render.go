package reviewui

import (
	"fmt"
	"time"

	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) drawRuns(c *screen.Canvas) {
	s := &a.runs
	if s.op.stage != opClosed {
		a.drawOperation(c)
		return
	}
	w, h := c.Size()
	width, height := min(108, w-2), min(max(7, len(s.all)+4), h-3)
	x, y := a.popupPosition(c, width, height)
	count := len(s.rows)
	title := "Actions"
	if s.parent != nil {
		title = a.tr("ジョブ", "Jobs")
	}
	if count > 0 {
		position := fmt.Sprint(s.index + 1)
		if s.missing {
			position = "-"
		}
		title += fmt.Sprintf(" %s/%d", position, count)
	}
	if s.parent != nil {
		name := s.parent.rows[s.parent.index].name
		if width >= 48 {
			name = screen.TailText(name, width-screen.TextWidth(title)-20)
		}
		title += " · " + name
	}
	drawPopupFrame(c, x, y, width, height, title, "")
	clock := a.tr(" 所要時間 ", " Duration ")
	if width >= 48 {
		size := screen.TextWidth(clock)
		c.Text(x+width-size-1, y, size, clock, style(muted, popupBG, false))
	}
	room, page := width-4, height-4
	start := max(0, min(count-page, s.index-page/2))
	now := time.Now()
	for i := start; i < min(count, start+page); i++ {
		row := s.rows[i]
		line := y + 1 + i - start
		a.mouse.add(x+1, line, width-2, 1, mouseTarget{run: i + 1})
		selected := !s.missing && i == s.index
		bg := popupBG
		if selected {
			bg = selectionBG
			c.Fill(x+1, line, width-2, 1, style(ink, bg, false))
			c.Text(x+1, line, 1, "▎", style(link, bg, true))
		}
		row.draw(c, x+2, line, room, bg, selected, now)
	}
	summary := s.summary(room)
	tone := ink
	if s.missing && !s.editing && count > 0 {
		summary = a.tr("対象なし · jk で再選択", "Gone · jk to reselect")
		if room < 22 {
			summary = a.tr("要再選択 jk", "Gone · jk")
		}
		tone = yellow
	}
	c.Text(x+2, y+height-3, room, summary, style(tone, popupBG, true))
	hint := a.actionHints(room)
	fg := link
	switch {
	case s.editing:
		hint = a.tr("Enter 確定  Esc", "Enter Apply  Esc")
	case a.poll.limited(now):
		hint = a.limitNotice(room, now)
	case s.pending != nil:
		hint = a.tr("取得中…  Esc", "Loading…  Esc")
	case s.err != nil:
		hint = a.runsError(s.err, room)
		fg = red
	case count == 0 && s.query != "":
		hint = a.tr("該当なし  Esc", "No matches  Esc")
	case count == 0:
		hint = a.tr("データなし r Esc", "Empty  r Esc")
	}
	c.Text(x+2, y+height-2, room, hint, style(fg, popupBG, true))
}

func (a *app) actionHints(room int) string {
	target := a.tr("ジョブ", "Jobs")
	if a.runs.parent != nil {
		target = a.tr("ログ", "Log")
	}
	hint := "a " + a.tr("操作", "Manage") + "  jk  Enter " + target + a.tr("  / 検索  r 更新  o 開く  y コピー  ? ヘルプ  Esc 戻る", "  / Find  r Refresh  o Open  y Copy  ? Help  Esc Back")
	if screen.TextWidth(hint) <= room {
		return hint
	}
	if room >= 36 {
		return "jk  Enter " + target + "  / a r o/y ? Esc"
	}
	if short := "jk Enter " + target + " / a ? Esc"; screen.TextWidth(short) <= room {
		return short
	}
	if room >= 22 {
		return "jk Enter / a r ? Esc"
	}
	return "jk Enter a ? Esc"
}

func (s *runsState) summary(room int) string {
	if s.editing {
		return "/" + screen.TailText(s.query, room-2) + "▏"
	}
	row, ok := s.selected()
	if s.query != "" {
		text := "/" + screen.TailText(s.query, room-1)
		if !ok {
			return text
		}
		if info := text + " · " + row.name; screen.TextWidth(info) <= room {
			return info
		}
		return text
	}
	if !ok {
		return ""
	}
	outcome := row.conclusion
	if outcome == "" {
		outcome = row.status
	}
	summary := outcome
	if row.event != "" {
		summary += " · " + row.event
		if screen.TextWidth(summary) > room {
			summary = outcome + " " + row.event
		}
		if screen.TextWidth(summary) > room {
			summary = row.event
		}
	}
	if row.branch != "" && screen.TextWidth(summary)+5 <= room {
		summary += " · " + row.branch
	}
	if id := fmt.Sprintf(" · #%d", row.id); screen.TextWidth(summary+id) <= room {
		summary += id
	}
	return summary
}

func (row actionRow) draw(c *screen.Canvas, x, y, room, bg int, selected bool, now time.Time) {
	marker, fg := stateMark(row.state), stateColor(row.state)
	if row.conclusion == "skipped" || row.conclusion == "cancelled" {
		marker, fg = "−", muted
	}
	c.Text(x, y, 1, marker, style(fg, bg, true))
	duration := "—"
	if d := row.duration(now); d > 0 || row.status == "in_progress" {
		duration = replayClock(d)
		if row.event != "" && row.conclusion != "" {
			duration = "~" + duration
		}
	}
	c.Text(x+room-screen.TextWidth(duration), y, screen.TextWidth(duration), duration, style(ink, bg, selected))
	name := row.name
	if name == "" {
		name = fmt.Sprintf("#%d", row.id)
	}
	available := room - 2 - max(6, screen.TextWidth(duration)) - 1
	if room >= 47 {
		stamp := "—"
		if !row.created.IsZero() {
			stamp = row.created.Local().Format("01/02 15:04")
		}
		c.Text(x+room-22, y, 11, stamp, style(muted, bg, false))
		available = room - 26
	}
	if room >= 76 && row.event != "" {
		available -= 38
		c.Text(x+4+available, y, 16, row.branch, style(link, bg, false))
		c.Text(x+21+available, y, 17, row.event, style(muted, bg, false))
	} else if row.branch != "" && available >= screen.TextWidth(name)+6 {
		name += " · " + row.branch
	}
	c.Text(x+2, y, available, name, style(ink, bg, selected))
}

// The PR under the popup may have no relation to this workflow.
func (a *app) drawActionsContext(c *screen.Canvas) {
	w, h := c.Size()
	c.Fill(0, h-1, w, 1, style(muted, chrome, false))
	text := "Actions"
	if row, ok := a.runs.selected(); ok {
		id := fmt.Sprintf("#%d", row.id)
		text = id + " · " + row.name
		if !row.created.IsZero() {
			stamp := row.created.Local().Format("01/02 15:04")
			if screen.TextWidth(text+" · "+stamp) <= w-4 {
				text += " · " + stamp
			}
		}
	}
	if a.helpOpen {
		text = a.tr("ヘルプ · Esc で戻る", "Help · Esc Back")
	}
	c.Text(2, h-1, w-4, text, style(link, chrome, true))
}
