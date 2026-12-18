package reviewui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/anton-fuji/ghatop/internal/logview"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) drawJobLog(c *screen.Canvas) {
	width, height := c.Size()
	view := a.jobLog
	target := view.target()
	start := a.logStart()
	data, loaded := a.pages[view.key()]
	flag := a.logScope(data.log, width-24)
	left := 2
	if !a.zoom.active {
		title := a.tr("ジョブログ", "Job log")
		if view.original != nil {
			title = a.tr("成功時との差分", "Failure diff")
		}
		label := fmt.Sprintf("%s  #%d", title, target.PRNumber)
		if view.repository {
			label = fmt.Sprintf(a.tr("%s · 実行 %d", "%s · Run %d"), title, target.Check.RunID)
		}
		if len(view.targets) > 1 {
			label += fmt.Sprintf("  %d/%d", view.index+1, len(view.targets))
		}
		if !view.repository && width >= 64 && view.original == nil && target.Check.RunID > 0 {
			label += fmt.Sprintf(a.tr("  ·  実行 %d", "  ·  Run %d"), target.Check.RunID)
		}

		if view.repository || (width >= splitAt && height >= 15) {
			left = 4
			mark, fg := view.mark()
			c.Text(2, 3, 1, mark, style(fg, base, true))
		}
		available := width - 2 - left
		if flag != "" {
			size := min(screen.TextWidth(flag), available-4)
			c.Text(width-2-size, 2, size, flag, style(yellow, base, true))
			available -= size + 1
		}
		c.Text(left, 2, available, label, style(link, base, true))
		c.Text(left, 3, width-2-left, screen.TailText(target.Check.Name, width-2-left), style(ink, base, true))
	}

	switch {
	case !loaded:
		msg := a.tr("ログを読み込み中", "Loading job log")
		if view.original != nil {
			msg = a.tr("成功時のログと比較中", "Comparing with last success")
		}
		c.Text(2, start-1, width-4, msg, style(muted, base, false))
		return
	case data.err != nil:
		if view.repository {
			c.Text(2, start-1, width-4, a.runsError(data.err, width-4), style(yellow, base, true))
			return
		}
		msg := a.retryHint() + a.tr(" · ログ取得エラー", " · Log unavailable")
		if view.original != nil {
			msg = a.retryHint() + a.tr(" · 比較できません", " · Diff unavailable")
		}
		c.Text(2, start-1, width-4, msg, style(yellow, base, true))
		for i, row := range screen.WrapWords(a.label(describeRefreshIssue(data.err).hint), width-4) {
			if start+i >= height-2 {
				break
			}
			c.Text(2, start+i, width-4, row, style(muted, base, false))
		}
		return
	case len(data.log.Lines) == 0:
		c.Text(2, start-1, width-4, a.tr("ログ出力なし", "No log output"), style(muted, base, false))
		return
	}
	log := data.log
	step := log.FailedStep
	if step == "" {
		step = a.tr("出力", "Output")
	}
	digits := len(strconv.Itoa(log.OmittedBefore + len(log.Lines)))
	textX := digits + 6
	compactDiff := view.original != nil && width < 48
	if compactDiff {
		textX = 3
	}
	page := max(1, height-2-start)
	visible := view.Layout(log, max(2, width-textX-2), page, view.original != nil)
	if log.Truncated && a.zoom.active {
		c.Text(left, start-1, width-4, flag, style(yellow, base, true))
		left += min(width-6, screen.TextWidth(flag)+1)
	}
	space := width - 2 - left
	if label := view.errorLabel(log); label != "" {
		size := min(space, screen.TextWidth(label))
		if size+12 > space {
			size = space
		}
		x := width - 2 - size
		count, location, _ := strings.Cut(label, "  ")
		prefix := screen.TextWidth(count) + 2
		if size < screen.TextWidth(label) {
			// Keep the source line visible even if the counter has to disappear.
			location = screen.TailText(label, size)
		} else {
			c.Text(x, start-1, prefix, count, style(red, base, true))
			x += prefix
		}
		c.Text(x, start-1, width-2-x, location, style(link, base, true))
		if i := strings.LastIndexByte(location, ':'); i >= 0 {
			offset := screen.TextWidth(location[:i])
			c.Text(x+offset, start-1, width-2-x-offset, location[i:], style(yellow, base, true))
		}
		space -= size + 2
	}
	c.Text(left, start-1, space, step, style(yellow, base, false))
	if view.original != nil {
		c.Text(width-2, start-1, 1, scrollIndicator(view.Top, view.RowCount(), page), style(link, base, true))
	}
	a.drawLogRows(c, log, visible, start, textX, digits, compactDiff)
}

func (a *app) drawLogRows(c *screen.Canvas, log review.JobLog, visible []logview.Row, start, textX, digits int, compactDiff bool) {
	view := a.jobLog
	width, _ := c.Size()
	for i, row := range visible {
		y := start + i
		_, isError := slices.BinarySearch(view.Errors, row.Line)
		fg, bg, markerFG := ink, base, 0
		tone, separator := muted, rule
		if view.original != nil {
			tone, separator = diffLineNumber, diffSeparator
			line := log.Lines[row.Line]
			switch {
			case strings.HasPrefix(line, "+ "):
				fg, bg, markerFG = logAddedText, logAddedBG, additionFG
			case strings.HasPrefix(line, "- "):
				fg, bg, markerFG = logRemovedText, logRemovedBG, deletionFG
			case strings.HasPrefix(line, "@@"):
				fg, bg = diffHunkFG, logHunkBG
			default:
				fg = diffContextFG
			}
		}
		if isError {
			tone = red
		}
		selected := view.Match == row.Line
		if selected {
			bg = selectionBG
			c.Fill(2, y, width-4, 1, style(ink, bg, false))
			c.Text(2, y, 1, "›", style(selectionMarker, bg, true))
		} else if bg != base {
			c.Fill(2, y, width-4, 1, style(fg, bg, false))
		}
		if row.First {
			markerX := 2
			if selected {
				markerX++
			}
			if isError {
				c.Text(markerX, y, 1, "!", style(red, bg, true))
			} else if view.original == nil && log.FailedLine == row.Line {
				c.Text(markerX, y, 1, "×", style(red, bg, true))
			}
		}
		if width >= 64 {
			c.Text(textX-2, y, 1, "│", style(separator, bg, false))
		}
		if compactDiff {
			if !row.First && !selected {
				c.Text(2, y, 1, "↳", style(muted, bg, false))
			}
		} else if row.First {
			c.Text(4, y, digits, fmt.Sprintf("%*d", digits, log.OmittedBefore+row.Line+1), style(tone, bg, isError))
		} else {
			c.Text(4, y, 1, "↳", style(muted, bg, false))
		}
		bold := isError || selected
		c.Text(textX, y, width-textX-2, row.Text, style(fg, bg, bold))
		if row.First && markerFG != 0 {
			c.Text(textX, y, 1, log.Lines[row.Line][:1], style(markerFG, bg, bold || a.Theme != "dark"))
		}
		if column, match := view.Highlight(view.Top+i, row); match != "" {
			c.Text(textX+column, y, width-textX-2-column, match, style(yellow, bg, true))
		}
	}
}

// Counts cover complete lines actually received. A '+' marks an unknown tail
// beyond the byte cap. Step fallback has its own line-number origin.
func (a *app) logScope(log review.JobLog, room int) string {
	if !log.Truncated {
		return ""
	}
	var marks []string
	if log.StepOnly {
		marks = append(marks, a.tr("ステップ", "Step"))
	}
	if log.OmittedBefore > 0 {
		marks = append(marks, fmt.Sprintf("↑%d", log.OmittedBefore))
	}
	if log.OmittedAfter > 0 || log.DownloadLimited {
		tail := fmt.Sprintf("↓%d", log.OmittedAfter)
		if log.DownloadLimited {
			tail += "+"
			if log.OmittedAfter == 0 {
				tail = "↓?"
			}
		}
		marks = append(marks, tail)
	}
	label := a.tr("途中省略", "Truncated")
	if len(marks) == 0 {
		return label
	}
	short := strings.Join(marks, " ")
	if !log.StepOnly && screen.TextWidth(label+" "+short) <= room {
		return label + " " + short
	}
	return short
}
