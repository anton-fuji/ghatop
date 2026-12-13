package reviewui

import (
	"fmt"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/screen"
)

func countdown(d time.Duration) string {
	seconds := int64(max(0, d-time.Nanosecond)/time.Second) + 1
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	if seconds >= 3600 {
		return fmt.Sprintf("%dh%02dm", seconds/3600, seconds/60%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

// The small header display shares the scheduler's deadline. No separate
// animation timer or background colour is needed.
func (a *app) drawSync(c *screen.Canvas, start, repoWidth int, source string, now time.Time) int {
	if a.View.Source != "github" {
		return repoWidth
	}
	room := repoWidth - start + 1 - 6
	free := repoWidth - screen.TextWidth(source) - start
	label, fg := a.freshnessLabel(now, room)
	remaining := a.poll.deadline().Sub(now)
	mode := "SYNC"
	color := green
	switch {
	case a.poll.limited(now):
		remaining = a.poll.limitedUntil.Sub(now)
		mode, color = "LIMIT", yellow
	case a.loading:
		mode = "FETCH"
	case a.refreshFailed && !a.poll.next.IsZero():
		mode, color = "RETRY", yellow
	}
	if mode == "LIMIT" || mode == "RETRY" {
		wait := countdown(remaining)
		short := "API"
		if mode == "RETRY" {
			short = "↻"
		}
		age := label
		label = "! " + mode + " " + wait
		if screen.TextWidth(label) > room {
			label = "! " + short + " " + wait
		}
		if screen.TextWidth(label) > room {
			label = "! " + wait
		}
		if screen.TextWidth(label) > room {
			label = "!"
		}
		if age != "" && screen.TextWidth(age+"  "+label) <= free && !strings.HasPrefix(age, "!") {
			label = age + "  " + label
		}
		fg = color
	} else if mode == "FETCH" && free >= 7 {
		label, fg = a.motion.spinner()+" FETCH", link
		if free >= 26 {
			// Request length is unknown, so sweep a short pulse rather than
			// claiming a completion percentage.
			pos := a.motion.phase % 12
			if pos > 6 {
				pos = 12 - pos
			}
			label += " " + strings.Repeat("─", pos) + "━━━" + strings.Repeat("─", 6-pos)
		}
	}
	end := repoWidth + 2
	if mode == "SYNC" && remaining > 0 && a.pollInterval() > 0 {
		const cells = 9
		wait := countdown(remaining)
		span := len(mode) + cells + len(wait) + 4
		// Reserve room for the mode if it cannot fit next to the keys.
		name, _ := a.mode()
		if free >= span+screen.TextWidth(label)+2+len(name) {
			x := end - span
			c.Text(x, 0, len(mode), mode, style(color, chrome, true))
			x += len(mode) + 1
			progress := 1 - float64(remaining)/float64(a.pollInterval())
			filled := min(cells-1, max(0, int(progress*cells)))
			c.Text(x, 0, cells, strings.Repeat("━", filled)+"╸", style(link, chrome, true))
			c.Text(x+filled+1, 0, cells-filled-1, strings.Repeat("─", cells-filled-1), style(wire, chrome, false))
			c.Text(x+cells+1, 0, len(wait), wait, style(ink, chrome, true))
			if a.jobLog == nil && !a.titleOpen && a.prompt == noPrompt {
				a.mouse.add(end-span, 0, span, 1, mouseTarget{key: 'r'})
			}
			repoWidth -= span + 1
		}
	}
	size := screen.TextWidth(label)
	if size > 0 && size <= room {
		repoWidth -= size + 1
		c.Text(3+repoWidth, 0, size, label, style(fg, chrome, true))
	}
	return repoWidth
}

func (a *app) limitNotice(width int, now time.Time) string {
	wait := countdown(a.poll.limitedUntil.Sub(now))
	text := a.tr("API制限 · 残り ", "API limit · ") + wait
	if width >= 56 {
		text += a.tr("  │  再試行可能 ", "  │  retry at ") + a.poll.limitedUntil.Local().Format("15:04:05")
	}
	if screen.TextWidth(text) > width-4 {
		return "API · " + wait
	}
	return text
}
