package reviewui

import (
	"fmt"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// The dashboard uses the space around the two panes for its borders, so the
// same number of content rows remains available at short terminal heights.
func (a *app) dashboard() bool {
	return !a.zoom.active && a.width >= splitAt && a.height >= 15 && !a.detailFocus && !a.titleOpen && a.jobLog == nil
}

func (a *app) drawDashboard(c *screen.Canvas, prs []review.PR) {
	w, h := c.Size()
	left := a.mouse.split(w, min(60, w*46/100))
	top, bottom := bodyTop-2, h-3
	if len(prs) == 0 {
		paneBorder(c, 1, top, w-2, bottom, link)
		a.drawList(c, 2, top+1, w-4, a.bodyHeight(), prs)
		return
	}
	paneBorder(c, 1, top, left-2, bottom, link)
	paneBorder(c, left, top, w-left-1, bottom, rule)
	paneCaption(c, 1, top, left-2, a.tr("一覧", "Queue"), link)
	paneCaption(c, left, top, w-left-1, a.tr("プレビュー", "Preview"), muted)
	a.drawList(c, 2, top+1, left-4, a.bodyHeight(), prs)
	a.drawCheckMeter(c, 2, top+1, left-4, a.bodyHeight(), len(prs))
	a.drawDetail(c, left+1, top+1, w-left-3, a.bodyHeight())
}

func paneBorder(c *screen.Canvas, x, top, width, bottom, fg int) {
	border := style(fg, base, false)
	edge := strings.Repeat("─", width-2)
	c.Text(x, top, width, "╭"+edge+"╮", border)
	c.Text(x, bottom, width, "╰"+edge+"╯", border)
	for y := top + 1; y < bottom; y++ {
		c.Text(x, y, 1, "│", border)
		c.Text(x+width-1, y, 1, "│", border)
	}
}

// Keep the job name visible even when a workflow prefix is very long.
func drawCheckPreview(c *screen.Canvas, x, y, width, bg int, pr review.PR) {
	var first string
	failed := 0
	for _, check := range pr.Checks {
		if check.State == review.Failing {
			if failed == 0 {
				first = check.Name
			}
			failed++
		}
	}
	if failed == 0 {
		if pr.Head != "" {
			c.Text(x, y, 2, "╰─", style(rule, bg, false))
			c.Text(x+3, y, width-3, pr.Head, style(muted, bg, false))
		}
		return
	}
	suffix := ""
	if failed > 1 {
		suffix = fmt.Sprintf(" +%d", failed-1)
	}
	c.Text(x, y, 2, "╰─", style(rule, bg, false))
	c.Text(x+3, y, width-3, screen.TailText(first, width-3-len(suffix))+suffix, style(red, bg, false))
}

func drawChangeStats(c *screen.Canvas, x, y, width int, stats *changeStats, label string) {
	add, del := fmt.Sprintf("+%d", stats.added), fmt.Sprintf("−%d", stats.deleted)
	if screen.TextWidth(label+"  "+add+"  "+del) > width {
		label = stats.shortLabel
	}
	offset := 0
	for i, part := range []string{label, add, del} {
		c.Text(x+offset, y, width-offset, part, style([]int{ink, green, red}[i], base, i > 0))
		offset += screen.TextWidth(part) + 2
	}
	const cells = 8
	total := stats.added + stats.deleted
	if width-offset < cells || total <= 0 {
		return
	}
	plus := (stats.added*cells + total/2) / total
	if stats.added > 0 && stats.deleted > 0 {
		plus = min(cells-1, max(1, plus))
	}
	c.Text(x+offset, y, plus, strings.Repeat("━", plus), style(green, base, true))
	c.Text(x+offset+plus, y, cells-plus, strings.Repeat("─", cells-plus), style(red, base, true))
}

// The status line may contain a refresh time or a warning. Keep it intact.
func drawDetailBorder(c *screen.Canvas, w, h int) {
	border := style(link, base, false)
	c.Text(0, 1, 2, " ╭", border)
	c.Text(w-2, 1, 2, "╮ ", border)
	c.Text(0, h-2, 2, " ╰", border)
	c.Text(w-2, h-2, 2, "╯ ", border)
	for y := 2; y < h-2; y++ {
		c.Text(1, y, 1, "│", border)
		c.Text(w-2, y, 1, "│", border)
	}
}

func paneCaption(c *screen.Canvas, x, y, width int, caption string, fg int) {
	c.Text(x+2, y, width-4, " "+caption+" ", style(fg, base, true))
}

// Use spare rows only. The totals cover all fetched PRs, independent of the list filter.
func (a *app) drawCheckMeter(c *screen.Canvas, x, y, w, h, count int) {
	_, stride := a.listLayout(count)
	free := h - 1 - count*stride
	if free < 5 {
		return
	}
	var counts checkCounts
	total := 0
	for _, pr := range a.prs {
		counts.add(pr.Checks)
		total += len(pr.Checks)
	}
	rows := a.countRows(counts)
	if total == 0 || free < len(rows)+1 {
		return
	}
	top := y + h - len(rows) - 1
	if free >= len(rows)+2 {
		top--
	}
	horizontal(c, x, top, w, rule, base)
	c.Text(x+2, top, w-4, fmt.Sprintf(a.tr(" 全PRのチェック  %d ", " All PR checks  %d "), total), style(link, base, true))
	digits := len(fmt.Sprint(total))
	cells := w - 17 - digits
	if cells < 2 {
		return
	}
	for i, row := range rows {
		line := top + 1 + i
		c.Text(x+2, line, 11, row.mark+" "+row.label, style(row.fg, base, row.n > 0))
		n := (row.n*cells + total/2) / total
		if row.n > 0 {
			n = max(n, 1)
		}
		// A quiet, dotted track keeps the distribution readable without color.
		c.Text(x+13, line, n, strings.Repeat("▰", n), style(row.fg, base, true))
		c.Text(x+13+n, line, cells-n, strings.Repeat("·", cells-n), style(rule, base, false))
		c.Text(x+w-2-digits, line, digits, fmt.Sprintf("%*d", digits, row.n), style(row.fg, base, true))
	}
}
