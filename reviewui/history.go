package reviewui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type jobTrend struct {
	name                    string
	marks                   []rune
	passed, failed, changes int
}

func historyMark(previous rune, outcome string) rune {
	if previous != 0 {
		return '?'
	}
	switch strings.ToLower(outcome) {
	case "success":
		return '✓'
	case "failure", "timed_out":
		return '×'
	}
	return '−'
}

// Compare one result per name per run. An ambiguous duplicate, skipped,
// cancelled or absent job contributes no sample to the pass rate.
func historyTrends(runs []review.HistoryRun) []jobTrend {
	byName := map[string]*jobTrend{}
	for i, run := range runs {
		for _, job := range run.Jobs {
			row := byName[job.Name]
			if row == nil {
				row = &jobTrend{name: job.Name, marks: make([]rune, len(runs))}
				byName[job.Name] = row
			}
			row.marks[i] = historyMark(row.marks[i], job.Outcome)
		}
	}
	rows := make([]jobTrend, 0, len(byName))
	for _, row := range byName {
		var previous rune
		for i, mark := range row.marks {
			switch mark {
			case '✓':
				row.passed++
			case '×':
				row.failed++
			case 0:
				row.marks[i] = '·'
				continue
			default:
				continue
			}
			if previous != 0 && previous != mark {
				row.changes++
			}
			previous = mark
		}
		rows = append(rows, *row)
	}
	slices.SortFunc(rows, func(a, b jobTrend) int {
		if x := cmp.Compare(b.failed, a.failed); x != 0 {
			return x
		}
		return cmp.Compare(a.name, b.name)
	})
	return rows
}

func passRate(passed, total int) string {
	if total == 0 {
		return "   —"
	}
	return fmt.Sprintf("%3d%%", (100*passed+total/2)/total)
}

// Split by run position, before excluding missing and skipped samples, so
// every row compares the same two time windows as the columns above it.
func halfRate(marks []rune) string {
	passed, total := 0, 0
	for _, mark := range marks {
		if mark == '✓' {
			passed++
		}
		if mark == '✓' || mark == '×' {
			total++
		}
	}
	return passRate(passed, total)
}

type historyColumns struct {
	nameWidth, rateX, halvesX, barX, pitch int
}

func wideHistoryColumns(x, width, count int, rows []jobTrend) historyColumns {
	const rateWidth = 14
	const halvesWidth = 18
	const minName = 20
	pitch := min(6, (width-rateWidth-minName)/count)
	available := width - count*pitch - rateWidth
	showHalves := count >= 4 && available >= minName+halvesWidth
	if showHalves {
		available -= halvesWidth
	}

	// A short or single-run history should not push rates to the far edge.
	longest := minName
	for _, row := range rows {
		longest = max(longest, screen.TextWidth(row.name)+2)
	}
	nameWidth := min(available, max(24, longest+2))
	col := historyColumns{nameWidth: nameWidth, rateX: x + nameWidth + 1, pitch: pitch}
	col.barX = col.rateX + rateWidth - 1
	if showHalves {
		col.halvesX = col.barX
		col.barX += halvesWidth
	}
	return col
}

func durationSummary(runs []review.HistoryRun) string {
	if len(runs) == 0 || runs[len(runs)-1].Duration <= 0 {
		return "—"
	}
	latest := runs[len(runs)-1].Duration
	label := replayClock(latest)
	if len(runs) > 1 && runs[len(runs)-2].Duration > 0 {
		label += fmt.Sprintf("  %+.0f%%", 100*(float64(latest)/float64(runs[len(runs)-2].Duration)-1))
	}
	return label
}

// Each terminal row supports eight levels. Keep a common zero baseline and
// leave a gap between runs so adjacent values don't merge into a single bar.
func drawDurationBars(c *screen.Canvas, x, y, height, pitch int, runs []review.HistoryRun) {
	var peak time.Duration
	for _, r := range runs {
		peak = max(peak, r.Duration)
	}
	levels := []rune(" ▁▂▃▄▅▆▇█")
	barWidth := max(1, pitch-1)
	for i, r := range runs {
		col := x + i*pitch
		if r.Duration <= 0 {
			c.Text(col, y+height-1, 1, "·", style(muted, base, false))
			continue
		}
		units := max(1, int(float64(height*8)*float64(r.Duration)/float64(peak)+0.5))
		fg := link
		if i == len(runs)-1 {
			fg = ink
		}
		for row := height - 1; row >= 0 && units > 0; row-- {
			c.Text(col, y+row, barWidth, strings.Repeat(string(levels[min(8, units)]), barWidth), style(fg, base, true))
			units -= 8
		}
	}
}

func (a *app) drawHistory(c *screen.Canvas, x, y, w, h int, run review.Workflow) {
	page, ok := a.pages[a.historyKey(run)]
	runs := page.history.Runs
	x, w = x+2, w-4
	var notice string
	switch {
	case a.runReplaced:
		notice = a.tr("4 で実行を選び直す", "4 Select a run")
	case a.View.Source != "demo" && run.RunID == 0:
		notice = a.tr("Actionsの実行なし", "No Actions run")
	case !ok:
		notice = a.tr("履歴を取得中", "Loading history")
	case page.err != nil:
		notice = a.tr("r 再試行 · 履歴取得エラー", "r Retry · History unavailable")
	case len(runs) == 0:
		notice = a.tr("完了した実行なし", "No completed runs")
	}
	if notice != "" {
		c.Text(x, y, w, notice, style(muted, base, true))
		if h > 1 && page.err != nil {
			c.Text(x, y+1, w, a.label(describeRefreshIssue(page.err).hint), style(muted, base, false))
		}
		return
	}
	rows := historyTrends(runs)
	if len(rows) == 0 {
		c.Text(x, y, w, a.tr("ジョブの記録なし", "No jobs recorded"), style(muted, base, false))
		return
	}
	if a.radar {
		a.drawRadar(c, x, y, w, h, radarRows(rows, runs))
		return
	}
	wide := w >= 54 && h >= 6
	if wide {
		pr, _ := a.selectedPR()
		caption := fmt.Sprintf(a.tr("%d件  古い → 新しい  ·  %s", "%d runs  oldest → newest  ·  %s"), len(runs), pr.Head)
		c.Text(x, y, w, caption, style(muted, base, true))
		y++
		h--
	}
	gap, stats := 1, 5
	var col historyColumns
	if wide {
		col = wideHistoryColumns(x, w, len(runs), rows)
		gap = col.pitch
		stats = 12
	}
	if h > 1 {
		label := durationSummary(runs)
		if wide {
			// Keep a row for the table heading and all previously visible jobs.
			height := min(3, max(1, h-1-len(rows)))
			mid := y + height/2
			c.Text(x, mid, col.nameWidth, a.tr("所要時間", "Duration"), style(link, base, true))
			valueX := max(x+10, min(col.rateX, col.barX-screen.TextWidth(label)-1))
			c.Text(valueX, mid, col.barX-valueX-1, label, style(link, base, true))
			drawDurationBars(c, col.barX, y, height, gap, runs)
			y += height
			h -= height
		} else {
			suffix := a.tr("→新", "→new")
			for _, bit := range strings.Fields(label) {
				if screen.TextWidth(suffix+" "+bit)+len(runs) > w {
					break
				}
				suffix += " " + bit
			}
			pitch := min(4, (w-screen.TextWidth(suffix))/len(runs))
			drawDurationBars(c, x, y, 1, pitch, runs)
			c.Text(x+pitch*len(runs), y, w-pitch*len(runs), suffix, style(link, base, true))
			y++
			h--
		}
	}
	// At minimum height there is only room for one line per job. Keep
	// the name and rate rather than showing a misleading partial sequence.
	showMarks := w-len(runs)*gap-stats-2 >= 5 || h >= 2
	nameWidth := w - len(runs)*gap - stats - 2
	if !showMarks {
		nameWidth = w - stats - 1
	}
	chartX := x + nameWidth + 1
	if wide {
		nameWidth = col.nameWidth
		chartX = col.barX + max(0, (gap-2)/2)
		horizontal(c, x, y, w, rule, base)
		c.Text(x, y, nameWidth, a.tr("ジョブ ", "Job "), style(muted, base, true))
		c.Text(col.rateX-1, y, stats+2, a.tr(" 成功率  件数 ", " Pass  Count  "), style(muted, base, true))
		if col.halvesX != 0 {
			half := len(runs) / 2
			title := fmt.Sprintf(a.tr(" 前%d件 → 後%d件 ", "First %d → Last %d"), half, len(runs)-half)
			c.Text(col.halvesX, y, 17, title+" ", style(muted, base, true))
		}
		y++
		h--
	}
	times := wide && h >= len(rows)+len(runs)+1
	legend := wide && h >= len(rows)+2 && (!times || h >= len(rows)+len(runs)+2)
	if legend {
		h--
	}
	stride := 1
	if w < 34 && h >= 2 {
		stride = 2
		nameWidth = w
		chartX = x
		stats = min(10, w-len(runs)-1)
	}
	capacity := h / stride
	a.historyTop = min(a.historyTop, max(0, len(rows)-capacity))
	c.Text(x+w+1, y, 1, scrollIndicator(a.historyTop, len(rows), capacity), style(link, base, true))
	for i, row := range rows[a.historyTop:min(a.historyTop+capacity, len(rows))] {
		tone := ink
		if row.failed > 0 {
			tone = red
		}
		name := screen.TailText(row.name, nameWidth)
		if row.changes >= 2 {
			name = "~ " + screen.TailText(row.name, nameWidth-2)
		}
		rowY := y + i*stride
		c.Text(x, rowY, nameWidth, name, style(ink, base, row.failed > 0))
		rowY += stride - 1
		if showMarks {
			drawMarks(c, chartX, rowY, gap, row.marks)
		}
		n := row.passed + row.failed
		rate := passRate(row.passed, n)
		if wide {
			c.Text(col.rateX, rowY, 4, rate, style(tone, base, true))
			if n > 0 {
				c.Text(col.rateX+7, rowY, 4, fmt.Sprintf("%d/%d", row.passed, n), style(muted, base, false))
			}
			if col.halvesX != 0 {
				half := len(row.marks) / 2
				first, last := halfRate(row.marks[:half]), halfRate(row.marks[half:])
				fg := ink
				if first == last {
					fg = muted
				}
				c.Text(col.halvesX, rowY, 16, " "+first+"   →  "+last, style(fg, base, false))
			}
			continue
		}
		if stats >= 9 && n > 0 {
			rate += fmt.Sprintf("%*s%d/%d", stats-8, "", row.passed, n)
		}
		c.Text(x+w-stats, rowY, stats, rate, style(tone, base, true))
	}
	key := a.tr("~ 結果が2回以上変化   − 対象外   · 未実行   ? 同名", "~ 2+ flips   − excluded   · absent   ? duplicate")
	if times {
		top := y + len(rows) + min(1, h-len(rows)-len(runs)-1)
		a.drawRunTimes(c, x, top, w, runs)
		if !legend && w >= screen.TextWidth(key)+22 {
			c.Text(x+w-screen.TextWidth(key)-1, top, screen.TextWidth(key)+1, " "+key, style(muted, base, false))
		}
	}
	if legend {
		c.Text(x, y+h, w, key, style(muted, base, false))
	}
}

func drawMarks(c *screen.Canvas, x, y, gap int, marks []rune) {
	for j, mark := range marks {
		fg := muted
		if mark == '✓' {
			fg = green
		} else if mark == '×' {
			fg = red
		}
		c.Text(x+j*gap, y, 1, string(mark), style(fg, base, true))
	}
}

// The same oldest-to-newest order as the job matrix, with exact run IDs.
func (a *app) drawRunTimes(c *screen.Canvas, x, y, w int, runs []review.HistoryRun) {
	horizontal(c, x, y, w, rule, base)
	c.Text(x, y, w, a.tr("実行別の所要時間 ", "Duration by run "), style(muted, base, true))
	var peak time.Duration
	digits := 1
	for _, r := range runs {
		peak = max(peak, r.Duration)
		digits = max(digits, len(fmt.Sprint(r.ID)))
	}
	cells := w - digits - 15
	for i, r := range runs {
		row := y + i + 1
		c.Text(x, row, digits+1, fmt.Sprintf("#%d", r.ID), style(ink, base, i == len(runs)-1))
		if r.Duration <= 0 {
			c.Text(x+digits+3, row, 1, "—", style(muted, base, false))
			continue
		}
		n := max(1, int(float64(cells)*float64(r.Duration)/float64(peak)+0.5))
		c.Text(x+digits+3, row, n, strings.Repeat("━", n), style(link, base, i == len(runs)-1))
		c.Text(x+w-10, row, 10, replayClock(r.Duration), style(ink, base, true))
	}
}

// Retain the run index on compact headers.
func (a *app) historyStamp(at time.Time, width int) string {
	if width < 24 {
		return at.Format("15:04")
	}
	if width < 40 {
		return "↻ " + at.Format("15:04:05")
	}
	return a.tr("履歴取得 ", "Fetched ") + at.Format("15:04:05")
}
