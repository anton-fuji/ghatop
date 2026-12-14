package reviewui

import (
	"fmt"

	"github.com/anton-fuji/ghatop/screen"
)

// Keep mode names stable across locales, like the keys that switch modes.
func (a *app) mode() (string, int) {
	switch {
	case a.helpOpen:
		return "HELP", link
	case a.runs.open:
		return "ACTIONS", link
	case a.prompt == commandPrompt:
		return "COMMAND", yellow
	case a.prompt == searchPrompt || a.prompt == logSearchPrompt:
		return "SEARCH", yellow
	case a.jobLog != nil:
		if a.jobLog.original != nil {
			return "LOG DIFF", link
		}
		_, fg := a.jobLog.mark()
		return "LOG", fg
	case a.titleOpen:
		return "TITLE", link
	case !a.detailFocus:
		return "NORMAL", green
	case a.tab == filesTab:
		return "DIFF", link
	case a.tab == conversationTab:
		return "TALK", link
	case a.tab == checksTab:
		switch a.checkView {
		case graphPane:
			return "GRAPH", link
		case boothPane:
			return "BOOTH", yellow
		case historyPane:
			if a.radar {
				return "RADAR", yellow
			}
			return "HISTORY", link
		case replayPane:
			return "REPLAY", yellow
		}
		return "CHECKS", link
	}
	return "REVIEW", link
}

// Never displace a shortcut or a prompt to fit the mode indicator.
func (a *app) drawMode(c *screen.Canvas, y, available int) int {
	name, fg := a.mode()
	tag := " " + name + " "
	if available >= len(tag)+4 {
		tag = " " + name + "  "
	}
	if available < len(tag)+2 {
		// When the shortcut row fills up, use the gap before the header hints.
		end := a.headerEnd
		start := 2 + screen.TextWidth(a.sourceLabel())
		if a.width >= splitAt {
			start += 2
		}
		if end-len(name) > start {
			c.Text(end-len(name), 0, len(name), name, style(fg, chrome, true))
		}
		return 2
	}
	c.Text(1, y, len(tag), tag, style(fg, active, true))
	c.Text(1+len(tag), y, 1, "│", style(fg, chrome, true))
	return len(tag) + 4
}

func (a *app) drawStatusLine(c *screen.Canvas, keys string) {
	w, h := c.Size()
	y := h - 1
	c.Fill(0, y, w, 1, style(muted, chrome, false))
	keyWidth := screen.TextWidth(keys)
	x := a.drawMode(c, y, w-4-keyWidth)
	a.drawKeyHints(c, x, y, w-x-2, keys, chrome)
	if w < splitAt {
		return
	}
	label, fg := a.selectionLabel()
	width := screen.TextWidth(label)
	if width > 0 && x+keyWidth+3+width <= w-2 {
		c.Text(w-2-width, y, width, label, style(fg, chrome, true))
	}
}

func (a *app) selectionLabel() (string, int) {
	if a.jobLog != nil {
		target := a.jobLog.target()
		if a.jobLog.repository {
			_, fg := a.jobLog.mark()
			return fmt.Sprintf("Job %d", target.Check.JobID), fg
		}
		return fmt.Sprintf("#%d", target.PRNumber), stateColor(target.Check.State)
	}
	if pr, ok := a.selectedPR(); ok {
		state := pr.State()
		return fmt.Sprintf("#%d  %s %s", pr.Number, stateMark(state), stateLabel(a, state)), stateColor(state)
	}
	return "", ink
}

// Use the two existing footer rows. Reserve notice space before placing
// optional context, so even long recovery instructions remain readable.
func (a *app) drawStatusRows(c *screen.Canvas, status, keys string) {
	w, h := c.Size()
	y := h - 2
	c.Fill(2, y, w-4, 1, style(ink, chrome, false))
	name, fg := a.mode()
	c.Text(3, y, len(name), name, style(fg, active, true))
	x := 3 + len(name) + 2
	right := w - 4
	if status != "" {
		right -= screen.TextWidth(status)
		c.Text(right, y, screen.TextWidth(status), status, style(link, chrome, false))
		right -= 2
	}
	segment := func(label string, tone int) bool {
		size := screen.TextWidth(label)
		if size == 0 || x+size+3 > right {
			return false
		}
		c.Text(x, y, 1, "│", style(rule, chrome, false))
		c.Text(x+3, y, size, label, style(tone, chrome, true))
		x += size + 5
		return true
	}
	// Keep the shortcut off the key row when it would displace navigation.
	hintY, hintBG := y+1, base
	hint := a.tr("z 最大化", "z Zoom")
	if a.zoom.active {
		hint = a.tr("z 元に戻す", "z Restore")
	}
	available := w - 6 - screen.TextWidth(keys)
	if available < screen.TextWidth(hint) {
		hint = "z ↗"
		if a.zoom.active {
			hint = "z ↙"
		}
	}
	size := screen.TextWidth(hint)
	hintX := w - size - 2
	if available < size {
		hintX, hintY, hintBG = right-size, y, chrome
		if !a.titleOpen {
			right = hintX - 2
		}
	}
	label, tone := a.selectionLabel()
	shown := segment(label, tone)
	if a.Agent != "" {
		tag := "AGENT"
		if a.WatchCI > 0 {
			tag = "WATCH"
		}
		segment(tag, link)
	}
	if shown && a.jobLog == nil {
		if pr, ok := a.selectedPR(); ok && len(pr.Checks) > 0 {
			var counts checkCounts
			counts.add(pr.Checks)
			rows := a.countRows(counts)
			total := 0
			for _, row := range rows {
				if row.n > 0 {
					total += 3 + len(fmt.Sprint(row.n))
				}
			}
			if x+total+3 <= right {
				c.Text(x, y, 1, "│", style(rule, chrome, false))
				x += 3
				for _, row := range rows {
					if row.n == 0 {
						continue
					}
					part := fmt.Sprintf("%s%d", row.mark, row.n)
					c.Text(x, y, screen.TextWidth(part), part, style(row.fg, chrome, true))
					x += screen.TextWidth(part) + 2
				}
			}
		}
	}
	c.Fill(0, y+1, w, 1, style(muted, base, false))
	a.drawKeyHints(c, 2, y+1, w-4, keys, base)
	if !a.titleOpen && hintX >= 3+len(name)+1 {
		c.Text(hintX, hintY, size, hint, style(link, hintBG, true))
		a.mouse.add(hintX, hintY, size, 1, mouseTarget{key: 'z'})
	}

}
