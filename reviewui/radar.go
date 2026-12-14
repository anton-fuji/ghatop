package reviewui

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type radarRow struct {
	jobTrend
	retry   string
	sameSHA bool
}

// Each column remains one run. The previous attempt is evidence of a flip,
// never an extra sample in the timeline or in the pass rate.
func radarRows(rows []jobTrend, runs []review.HistoryRun) []radarRow {
	previous := make([]map[string]rune, len(runs))
	for i, run := range runs {
		if len(run.PreviousJobs) == 0 {
			continue
		}
		marks := make(map[string]rune)
		for _, job := range run.PreviousJobs {
			marks[job.Name] = historyMark(marks[job.Name], job.Outcome)
		}
		previous[i] = marks
	}
	out := make([]radarRow, len(rows))
	for i, trend := range rows {
		row := radarRow{jobTrend: trend}
		bySHA := make(map[string]rune)
		for j, mark := range trend.marks {
			if mark != '✓' && mark != '×' {
				continue
			}
			if before := previous[j][trend.name]; (before == '✓' || before == '×') && before != mark {
				row.retry = fmt.Sprintf("%c→%c", before, mark)
			}
			if sha := runs[j].HeadSHA; sha != "" {
				if before := bySHA[sha]; before != 0 && before != mark {
					row.sameSHA = true
				}
				bySHA[sha] = mark
			}
		}
		out[i] = row
	}
	slices.SortStableFunc(out, func(a, b radarRow) int {
		if x := cmp.Compare(b.priority(), a.priority()); x != 0 {
			return x
		}
		return cmp.Compare(b.changes, a.changes)
	})
	return out
}

func (r radarRow) priority() int {
	switch {
	case r.retry != "":
		return 3
	case r.sameSHA:
		return 2
	case r.changes >= 2:
		return 1
	default:
		return 0
	}
}

func (a *app) radarSignal(row radarRow) (string, int) {
	switch {
	case row.retry != "":
		return a.tr("再実行 ", "Retry ") + row.retry, yellow
	case row.sameSHA:
		return a.tr("同一SHA", "Same SHA"), yellow
	case row.changes >= 2:
		return a.tr("変動あり", "Variable"), link
	case row.passed+row.failed < 3:
		return a.tr("件数不足", "Too few"), muted
	default:
		return "—", muted
	}
}

func (a *app) drawRadar(c *screen.Canvas, x, y, w, h int, rows []radarRow) {
	// Keep all three metrics even with only two lines on a narrow terminal.
	wide := w >= 58 && h >= 3
	stride := min(h, 2)
	if h == 3 && !wide {
		stride = 3
	}
	count := len(rows[0].marks)
	pitch := max(1, min(5, (w-55)/count))
	signalX := x + w - 14
	chartX := signalX - max(5, count*pitch) - 1
	flipX := chartX - 8
	passX := flipX - 8
	showCount := flipX-x >= 35
	if showCount {
		passX -= 7
	}
	if wide {
		stride = 1
		horizontal(c, x, y, w, rule, base)
		c.Text(x, y, passX-x, a.tr("ジョブ ", "Job "), style(muted, base, true))
		c.Text(passX-1, y, 8, a.tr(" 成功率 ", " Pass "), style(muted, base, true))
		if showCount {
			c.Text(passX+6, y, 7, a.tr(" 件数 ", " Count "), style(muted, base, true))
		}
		c.Text(flipX-1, y, 8, a.tr(" 反転 ", " Flips "), style(muted, base, true))
		order := a.tr("→新 ", "→new ")
		if signalX-chartX >= 16 {
			order = a.tr("古い → 新しい ", "Oldest → newest ")
		}
		c.Text(chartX, y, signalX-chartX, order, style(muted, base, true))
		c.Text(signalX, y, 14, a.tr("手がかり ", "Signal "), style(muted, base, true))
		y++
		h--
	}
	capacity := h / stride
	a.historyTop = min(a.historyTop, max(0, len(rows)-capacity))
	c.Text(x+w+1, y, 1, scrollIndicator(a.historyTop, len(rows), capacity), style(link, base, true))
	for i, row := range rows[a.historyTop:min(len(rows), a.historyTop+capacity)] {
		line := y + i*stride
		total := row.passed + row.failed
		rate := passRate(row.passed, total)
		samples := fmt.Sprintf("%d/%d", row.passed, total)
		if total == 0 {
			samples = "—"
		}
		label, tone := a.radarSignal(row)
		if wide {
			c.Text(x, line, passX-x-1, screen.TailText(row.name, passX-x-1), style(ink, base, row.priority() > 0))
			c.Text(passX, line, 4, rate, style(ink, base, true))
			if showCount {
				c.Text(passX+7, line, 4, samples, style(muted, base, false))
			}
			c.Text(flipX, line, 3, fmt.Sprint(row.changes), style(tone, base, true))
			drawMarks(c, chartX, line, pitch, row.marks)
			c.Text(signalX, line, 14, label, style(tone, base, true))
			continue
		}
		c.Text(x, line, w-5, screen.TailText(row.name, w-5), style(ink, base, true))
		c.Text(x+w-4, line, 4, rate, style(ink, base, true))
		if stride == 3 {
			drawMarks(c, x, line+1, 1, row.marks)
			order := a.tr("→新", "→new")
			if count+2+screen.TextWidth(order)+len(samples) <= w {
				c.Text(x+count+1, line+1, w-count-1, order, style(muted, base, true))
			}
			c.Text(x+w-len(samples), line+1, len(samples), samples, style(muted, base, true))
			line++
		}
		if stride >= 2 {
			stats := fmt.Sprintf(a.tr("反転%d  %s", "Flips %d  %s"), row.changes, label)
			if screen.TextWidth(stats) > w {
				stats = fmt.Sprintf("↕%d %s", row.changes, label)
			}
			start := x
			if stride == 2 && count+1+screen.TextWidth(stats) <= w {
				drawMarks(c, x, line+1, 1, row.marks)
				start += len(row.marks) + 1
			}
			c.Text(start, line+1, w-(start-x), stats, style(tone, base, true))
		}
	}
	if wide && h >= len(rows)+2 {
		c.Text(x, y+len(rows)+1, w, a.tr("再実行は直前の試行と比較。反転は実行間の成功と失敗の切り替わり。", "Retry compares attempts. Flips count changes between runs."), style(muted, base, false))
	}
}
