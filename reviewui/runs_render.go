package reviewui

import (
	"fmt"
	"image"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/screen"
)

// Column offsets from the right edge of the row, including the duration.
const (
	actionDateOffset   = 25
	actionDateWidth    = 10
	actionDateMin      = 47
	actionEventOffset  = 43
	actionBranchOffset = 60
	actionWide         = 76
)

func (a *app) drawRuns(c *screen.Canvas) {
	s := &a.runs
	w, h := c.Size()
	width, height := w-2, h-2
	x, y := 1, 1
	room := width - 4
	// The run list is the main view, not a popup over a selected PR.
	a.mouse.popup = image.Rect(0, 0, w, h)
	count := len(s.Rows)
	title := "Actions"
	if s.Parent() != nil {
		title = a.tr("ジョブ", "Jobs")
	}
	if count > 0 {
		position := fmt.Sprint(s.Index + 1)
		if s.Missing {
			position = "-"
		}
		title += fmt.Sprintf(" %s/%d", position, count)
	}
	if s.Parent() != nil {
		name := s.Parent().Name
		limit := width - 6
		if room >= actionDateMin {
			limit = room - actionDateOffset - 2
		} else if width >= 48 {
			limit = width - 15
		}
		if n := limit - screen.TextWidth(title) - 3; n > 0 && name != "" {
			title += " · " + screen.TailText(name, n)
		}
	}
	drawPopupFrame(c, x, y, width, height, title, "")
	clock := a.tr(" 所要時間 ", " Duration ")
	if width >= 48 {
		size := screen.TextWidth(clock)
		c.Text(x+width-size-1, y, size, clock, style(muted, popupBG, false))
	}
	if room >= actionDateMin {
		right := x + 2 + room
		caption := func(offset int, label string) {
			c.Text(right-offset-1, y, screen.TextWidth(label), label, style(muted, popupBG, false))
		}
		if room >= actionWide && s.Parent() == nil {
			caption(actionBranchOffset, a.tr(" ブランチ ", " Branch "))
			caption(actionEventOffset, a.tr(" イベント ", " Event "))
		}
		caption(actionDateOffset, a.tr(" 開始 ", " Started "))
	}
	start, end := s.visibleRange(h)
	now := time.Now()
	for i := start; i < end; i++ {
		row := s.Rows[i]
		line := y + 1 + i - start
		a.mouse.add(x+1, line, width-2, 1, mouseTarget{run: i + 1})
		selected := !s.Missing && i == s.Index
		bg := popupBG
		if selected {
			bg = runSelectionBG
			c.Fill(x+1, line, width-2, 1, style(ink, bg, false))
			c.Text(x+1, line, 1, "▌", style(selectionMarker, bg, true))
		}
		a.drawActionRow(row, c, x+2, line, room, bg, selected, now)
	}
	summary := s.summary(room)
	tone := ink
	if s.Missing && !s.Editing && count > 0 {
		summary = a.tr("対象なし · jk で再選択", "Gone · jk to reselect")
		if room < 22 {
			summary = a.tr("要再選択 jk", "Gone · jk")
		}
		tone = yellow
	}
	c.Text(x+2, y+height-3, room, summary, style(tone, popupBG, true))
	var hint string
	fg := link
	switch {
	case s.Editing:
		hint = a.tr("Enter 確定  Esc", "Enter Apply  Esc")
	case a.prefix == ' ':
		hint = a.spaceHints(room)
	case a.poll.limited(now):
		hint = a.limitNotice(room, now)
	case s.pending != nil:
		hint = a.tr("取得中…  Esc", "Loading…  Esc")
	case s.Err != nil:
		hint = a.runsError(s.Err, room)
		fg = red
	case count == 0 && s.Query != "":
		hint = a.tr("該当なし  Esc", "No matches  Esc")
	case count == 0:
		hint = a.tr("データなし r Esc", "Empty  r Esc")
	}
	if hint == "" {
		a.drawActionHints(c, x+2, y+height-2, room)
	} else {
		c.Text(x+2, y+height-2, room, hint, style(fg, popupBG, true))
	}
	if s.op.stage != opClosed {
		a.drawOperation(c)
	}
}

func (a *app) drawActionHints(c *screen.Canvas, x, y, room int) {
	target := a.tr("ジョブ", "Jobs")
	if a.runs.Parent() != nil {
		target = a.tr("ログ", "Log")
	}
	hint := "a " + a.tr("操作", "Manage") + "  jk  Enter " + target + a.tr("  / 検索  r 更新  o 開く  y コピー  ? ヘルプ  Esc 戻る", "  / Find  r Refresh  o Open  y Copy  ? Help  Esc Back")
	if screen.TextWidth(hint) <= room {
		drawHintText(c, x, y, room, hint, popupBG, nil)
		return
	}
	// Only the Enter target has a label in the compact footer.
	prefix, suffix := "jk Enter ", " / a ? Esc"
	if room >= 36 {
		prefix, suffix = "jk  Enter ", "  / a r o/y ? Esc"
	}
	keys := style(keyHintFG, popupBG, true)
	if screen.TextWidth(prefix+target+suffix) <= room {
		c.Text(x, y, room, prefix, keys)
		c.Text(x+len(prefix), y, screen.TextWidth(target), target, style(muted, popupBG, false))
		c.Text(x+len(prefix)+screen.TextWidth(target), y, len(suffix), suffix, keys)
		return
	}
	hint = "jk Enter a ? Esc"
	if room >= 22 {
		hint = "jk Enter / a r ? Esc"
	}
	c.Text(x, y, room, hint, keys)
}

func (s *runsState) summary(room int) string {
	if s.Editing {
		return "/" + screen.TailText(s.Query, room-2) + "▏"
	}
	row, ok := s.Selected()
	if s.Query != "" {
		text := "/" + screen.TailText(s.Query, room-1)
		if !ok {
			return text
		}
		if info := text + " · " + row.Name; screen.TextWidth(info) <= room {
			return info
		}
		return text
	}
	if !ok {
		return ""
	}
	outcome := row.Conclusion
	if outcome == "" {
		outcome = row.Status
	}
	summary := outcome
	if row.Event != "" {
		summary += " · " + row.Event
		if screen.TextWidth(summary) > room {
			summary = outcome + " " + row.Event
		}
		if screen.TextWidth(summary) > room {
			summary = row.Event
		}
	}
	if row.Branch != "" && screen.TextWidth(summary)+5 <= room {
		summary += " · " + row.Branch
	}
	if id := fmt.Sprintf(" · #%d", row.ID); screen.TextWidth(summary+id) <= room {
		summary += id
	}
	return summary
}

func (a *app) drawActionRow(row actionsview.Row, c *screen.Canvas, x, y, room, bg int, selected bool, now time.Time) {
	marker, fg := stateMark(row.State), stateColor(row.State)
	if row.Conclusion == "skipped" || row.Conclusion == "cancelled" {
		marker, fg = "−", muted
	}
	c.Text(x, y, 1, marker, style(fg, bg, true))
	duration := actionDuration(row, now, min(room-5, actionDateOffset-actionDateWidth-1))
	durationWidth := screen.TextWidth(duration)
	c.Text(x+room-durationWidth, y, durationWidth, duration, style(ink, bg, selected))
	name := row.Name
	if name == "" {
		name = fmt.Sprintf("#%d", row.ID)
	}
	metadata, title := muted, ink
	if selected {
		metadata, title = ink, link
	}
	available := room - 2 - max(6, durationWidth) - 1
	if room >= actionDateMin {
		c.Text(x+room-actionDateOffset, y, actionDateWidth, a.actionAge(row.Started, now), style(metadata, bg, selected))
		available = room - actionDateOffset - 4
	}
	if room >= actionWide && row.Event != "" {
		available = room - actionBranchOffset - 4
		c.Text(x+room-actionBranchOffset, y, 16, row.Branch, style(branchFG, bg, selected))
		c.Text(x+room-actionEventOffset, y, 17, row.Event, style(metadata, bg, selected))
	} else if row.Branch != "" && available >= screen.TextWidth(name)+6 {
		offset := screen.TextWidth(name)
		c.Text(x+2+offset, y, 3, " · ", style(metadata, bg, selected))
		c.Text(x+5+offset, y, available-offset-3, row.Branch, style(branchFG, bg, selected))
	}
	c.Text(x+2, y, available, name, style(title, bg, selected))
}

// Keep the PR switch visible even when no runs were returned.
func (a *app) drawActionsContext(c *screen.Canvas) {
	w, h := c.Size()
	c.Fill(0, h-1, w, 1, style(muted, chrome, false))
	text := "Actions"
	var stamp string
	if row, ok := a.runs.Selected(); ok {
		id := fmt.Sprintf("#%d", row.ID)
		text = id + " · " + row.Name
		if !row.Started.IsZero() {
			layout := "2006/01/02 15:04:05"
			if w < 60 {
				layout = "01/02 15:04:05"
			}
			stamp = row.Started.Local().Format(layout)
		} else if !row.Created.IsZero() {
			stamp = a.tr("作成 ", "Created ") + row.Created.Local().Format("01/02 15:04")
		}
	}
	if a.helpOpen {
		stamp = ""
		text = a.tr("ヘルプ · Esc で戻る", "Help · Esc Back")
	}
	if a.runs.op.stage != opClosed {
		return
	}
	if !a.helpOpen && !a.runs.Editing && a.prompt == noPrompt && !a.quota.open && a.panel.kind == 0 {
		hint := "Tab PRs"
		if w >= 60 || (w >= 48 && stamp == "") {
			hint = "Tab PRs  ·  :prs"
		}
		size := screen.TextWidth(hint)
		x := w - 2 - size
		c.Text(x, h-1, size, hint, style(link, chrome, true))
		a.mouse.add(x, h-1, size, 1, mouseTarget{key: '\t'})
		w = x
		if a.status != (message{}) {
			stamp = ""
			text = a.label(a.status)
		} else if notice := a.deliveryNotice(); notice != "" {
			stamp = ""
			text = notice
		}
	}
	if stamp != "" && screen.TextWidth(text+" · "+stamp) <= w-4 {
		text += " · " + stamp
	} else if stamp != "" && w >= 34 {
		size := screen.TextWidth(stamp)
		c.Text(w-2-size, h-1, size, stamp, style(muted, chrome, false))
		w -= size + 2
	}
	c.Text(2, h-1, w-4, text, style(link, chrome, true))
}
