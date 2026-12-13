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
	case a.prompt == commandPrompt:
		return "COMMAND", yellow
	case a.prompt == searchPrompt || a.prompt == logSearchPrompt:
		return "SEARCH", yellow
	case a.prompt == editPrompt:
		return "EDIT", yellow
	case a.jobLog != nil:
		return "LOG", red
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
	a.drawKeyHints(c, x, y, w-x-2, keys)
	if w < splitAt {
		return
	}
	label, fg := "", ink
	if a.jobLog != nil {
		target := a.jobLog.target()
		label = fmt.Sprintf("#%d", target.PRNumber)
		fg = stateColor(target.Check.State)
	} else if pr, ok := a.selectedPR(); ok {
		state := pr.State()
		label = fmt.Sprintf("#%d  %s %s", pr.Number, stateMark(state), stateLabel(a, state))
		fg = stateColor(state)
	}
	width := screen.TextWidth(label)
	if width > 0 && x+keyWidth+3+width <= w-2 {
		right := w - 2 - width
		c.Text(right, y, width, label, style(fg, chrome, true))
		if right-x-keyWidth >= 5 {
			c.Text(right-3, y, 1, "│", style(rule, chrome, false))
		}
		if a.Agent != "" && right-x-keyWidth >= 15 {
			tag := "AGENT"
			if a.WatchCI > 0 {
				tag = "WATCH"
			}
			c.Text(right-10, y, len(tag), tag, style(link, chrome, true))
		}
	}
}
