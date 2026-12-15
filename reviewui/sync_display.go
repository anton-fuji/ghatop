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

func (a *app) syncFailed() bool {
	if a.runs.open {
		return a.runs.Err != nil || (a.WatchCI > 0 && a.refreshFailed)
	}
	return a.refreshFailed
}

// The small header display shares the scheduler's deadline. No separate
// animation timer or background colour is needed.
func (a *app) drawSync(c *screen.Canvas, start, repoWidth int, source string, now time.Time) int {
	if a.View.Source != "github" {
		return repoWidth
	}
	// A repository log is a snapshot. Only an explicit CI watch keeps
	// polling here, but a rate limit still applies to manual log reads.
	if a.jobLog != nil && a.jobLog.repository && a.WatchCI == 0 && !a.poll.limited(now) {
		return repoWidth
	}
	// Keep at least five cells for the repository even at the 22-column minimum.
	room := repoWidth - start + 1 - 5
	free := repoWidth - screen.TextWidth(source) - start
	label, fg := a.freshnessLabel(now, room)
	remaining := a.poll.deadline().Sub(now)
	mode, interval := a.syncMode(now)
	color := green
	switch {
	case a.poll.limited(now):
		remaining = a.poll.limitedUntil.Sub(now)
		mode, color = "LIMIT", yellow
	case a.loading || a.runs.pending != nil:
		mode = "FETCH"
	case a.syncFailed() && interval > 0 && !a.poll.next.IsZero():
		mode, color = "RETRY", yellow
	case a.syncFailed():
		// Preserve the failure message when no retry is scheduled.
		mode = ""
	case mode == "IDLE" || mode == "MANUAL":
		color = muted
	case mode == "PAUSED" || mode == "SAVER":
		color = yellow
	case mode == "WATCH":
		color = link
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
	} else if mode == "FETCH" {
		label, fg = "FETCH", link
		if room >= 7 {
			label = a.motion.spinner() + " FETCH"
		}
		if free >= 26 {
			// Request length is unknown, so sweep a short pulse rather than
			// claiming a completion percentage.
			pos := a.motion.phase % 12
			if pos > 6 {
				pos = 12 - pos
			}
			label += " " + strings.Repeat("─", pos) + "━━━" + strings.Repeat("─", 6-pos)
		}
	} else if mode != "" && (interval == 0 || !a.lastSync().IsZero() || !a.poll.next.IsZero()) {
		// Show the policy even when there is no countdown, or the bar won't fit.
		wait := ""
		if interval > 0 && remaining > 0 && a.idleFor(now) < pauseAfter {
			wait = countdown(remaining)
		}
		const cells = 9
		span := len(mode) + cells + len(wait) + 4
		name, _ := a.mode()
		if wait != "" && free >= span+screen.TextWidth(label)+2+len(name) {
			x := repoWidth + 2 - span
			if a.jobLog == nil && !a.titleOpen && a.prompt == noPrompt {
				a.mouse.add(x, 0, span, 1, mouseTarget{key: 'r'})
			}
			c.Text(x, 0, len(mode), mode, style(color, chrome, true))
			x += len(mode) + 1
			progress := 1 - float64(remaining)/float64(interval)
			filled := min(cells-1, max(0, int(progress*cells)))
			c.Text(x, 0, cells, strings.Repeat("━", filled)+"╸", style(link, chrome, true))
			c.Text(x+filled+1, 0, cells-filled-1, strings.Repeat("─", cells-filled-1), style(wire, chrome, false))
			c.Text(x+cells+1, 0, len(wait), wait, style(ink, chrome, true))
			repoWidth -= span + 1
		} else {
			compact := mode
			if wait != "" && len(mode)+1+len(wait) <= free {
				compact += " " + wait
			}
			if label != "" && screen.TextWidth(label)+2+len(compact) <= free {
				compact = label + "  " + compact
			}
			label, fg = compact, color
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
