package reviewui

import (
	"fmt"

	"github.com/anton-fuji/ghatop/internal/citrends"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) radarSignal(row citrends.RadarRow) (string, int) {
	switch row.Signal() {
	case citrends.Retry:
		return a.tr("再実行 ", "Retry ") + fmt.Sprintf("%c→%c", historyMarks[row.Before], historyMarks[row.After]), yellow
	case citrends.SameSHA:
		return a.tr("同一SHA", "Same SHA"), yellow
	case citrends.Variable:
		return a.tr("変動あり", "Variable"), link
	}
	if row.Passed+row.Failed < 3 {
		return a.tr("件数不足", "Too few"), muted
	}
	return "—", muted
}

func (a *app) drawRadar(c *screen.Canvas, x, y, w, h int, rows []citrends.RadarRow) {
	// Keep all three metrics even with only two lines on a narrow terminal.
	wide := w >= 58 && h >= 3
	stride := min(h, 2)
	if h == 3 && !wide {
		stride = 3
	}
	count := len(rows[0].Results)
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
	if a.local.query != "" {
		for i, r := range rows {
			a.local.add(i, r.Name, "")
		}
		a.local.reveal(&a.historyTop, capacity, w)
	}
	a.historyTop = min(a.historyTop, max(0, len(rows)-capacity))
	c.Text(x+w+1, y, 1, scrollIndicator(a.historyTop, len(rows), capacity), style(link, base, true))
	for i, row := range rows[a.historyTop:min(len(rows), a.historyTop+capacity)] {
		line := y + i*stride
		total := row.Passed + row.Failed
		rate := passRate(row.Passed, total)
		samples := fmt.Sprintf("%d/%d", row.Passed, total)
		if total == 0 {
			samples = "—"
		}
		label, tone := a.radarSignal(row)
		if wide {
			c.Text(x, line, passX-x-1, screen.TailText(row.Name, passX-x-1), a.local.rowStyle(a.historyTop+i, style(ink, base, row.Signal() != citrends.NoSignal)))
			c.Text(passX, line, 4, rate, style(ink, base, true))
			if showCount {
				c.Text(passX+7, line, 4, samples, style(muted, base, false))
			}
			c.Text(flipX, line, 3, fmt.Sprint(row.Changes), style(tone, base, true))
			drawMarks(c, chartX, line, pitch, row.Results)
			c.Text(signalX, line, 14, label, style(tone, base, true))
			continue
		}
		c.Text(x, line, w-5, screen.TailText(row.Name, w-5), a.local.rowStyle(a.historyTop+i, style(ink, base, true)))
		c.Text(x+w-4, line, 4, rate, style(ink, base, true))
		if stride == 3 {
			drawMarks(c, x, line+1, 1, row.Results)
			order := a.tr("→新", "→new")
			if count+2+screen.TextWidth(order)+len(samples) <= w {
				c.Text(x+count+1, line+1, w-count-1, order, style(muted, base, true))
			}
			c.Text(x+w-len(samples), line+1, len(samples), samples, style(muted, base, true))
			line++
		}
		if stride >= 2 {
			stats := fmt.Sprintf(a.tr("反転%d  %s", "Flips %d  %s"), row.Changes, label)
			if screen.TextWidth(stats) > w {
				stats = fmt.Sprintf("↕%d %s", row.Changes, label)
			}
			start := x
			if stride == 2 && count+1+screen.TextWidth(stats) <= w {
				drawMarks(c, x, line+1, 1, row.Results)
				start += len(row.Results) + 1
			}
			c.Text(start, line+1, w-(start-x), stats, style(tone, base, true))
		}
	}
	if wide && h >= len(rows)+2 {
		c.Text(x, y+len(rows)+1, w, a.tr("再実行は直前の試行と比較。反転は実行間の成功と失敗の切り替わり。", "Retry compares attempts. Flips count changes between runs."), style(muted, base, false))
	}
}
