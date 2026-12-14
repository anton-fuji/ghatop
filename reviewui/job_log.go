package reviewui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

const logBodyTop = 5

type logRow struct {
	line  int
	text  string
	first bool
}

type jobLogView struct {
	repository bool // A repository Actions run is independent of the selected PR.
	original   *jobLogView
	pr         review.PR
	workflow   review.Workflow
	targets    []review.CIFailure
	index      int
	top        int
	width      int
	rows       []logRow
	query      string
	match      int
	errors     []int
	errorIndex int
	bracket    rune
	timeout    <-chan time.Time
}

func (a *app) openRunLog(check review.Check) {
	a.jobLog = &jobLogView{
		repository: true,
		targets:    []review.CIFailure{{Check: check}},
		match:      -1,
	}
	a.runs.open = false
	a.status = message{}
}

var prLogOnly = message{"PRの失敗ログで利用できます", "Requires a failed PR job"}

func (v *jobLogView) mark() (string, int) {
	c := v.target().Check
	if strings.EqualFold(c.Outcome, "cancelled") {
		return "−", muted
	}
	return jobMark(review.Job{State: c.State, Outcome: c.Outcome})
}

func (v *jobLogView) target() review.CIFailure { return v.targets[v.index] }

func (v *jobLogView) key() pageKey {
	target := v.target()
	key := pageKey{tab: jobLogTab, pr: target.PRNumber, run: target.Check.RunID, job: target.Key()}
	if v.original != nil {
		key.tab = failureDiffTab
	}
	return key
}

func (a *app) jobLogHints(width int) string {
	keys := a.tr("jk スクロール  / 検索  n/N 次/前  Esc 戻る", "jk Scroll  / Find  n/N Match  Esc Back")
	if width < 65 {
		keys = "jk / nN Esc"
	}
	if len(a.jobLog.errors) > 0 {
		keys = a.tr("jk スクロール  [e ]e エラー  / 検索  n/N 次/前  Esc 戻る", "jk Scroll  [e ]e Errors  / Find  n/N Match  Esc Back")
		if screen.TextWidth(keys)+14 > width {
			keys = "jk [e ]e / nN Esc"
		}
	}
	data, loaded := a.pages[a.jobLog.key()]
	switch {
	case !loaded:
		keys = a.tr("Esc 戻る", "Esc Back")
	case data.err != nil:
		keys = a.tr("r 再試行  Esc 戻る", "r Retry  Esc Back")
	case len(data.log.Lines) == 0:
		keys = a.tr("r 再取得  Esc 戻る", "r Reload  Esc Back")
	}
	if a.jobLog.repository {
		if loaded && data.err == nil && len(data.log.Lines) > 0 && screen.TextWidth(keys)+10 <= width {
			keys += "  o/y"
		}
		return keys
	}
	if loaded && data.err == nil && len(data.log.Lines) > 0 {
		if a.jobLog.original != nil {
			keys = a.tr("jk 移動  / 検索  n/N 次/前  r 再比較  Esc ログ", "jk Scroll  / Find  n/N Match  r Compare  Esc Log")
			if screen.TextWidth(keys) > width-4 {
				keys = "jk / nN r Esc"
			}
		} else {
			more := a.tr("  gd 比較  gf 開く", "  gd Compare  gf Edit")
			if screen.TextWidth(keys+more) <= width-4 {
				keys += more
			} else if width >= 30 {
				keys = "jk [e ]e / nN gd gf Esc"
			}
		}
	}
	if len(a.jobLog.targets) > 1 && a.jobLog.original == nil {
		if screen.TextWidth(keys)+5 > width-4 && width >= 30 {
			keys = "jk [e ]e / gd gf Esc"
		}
		keys += "  [ ]"
	}
	if a.Agent != "" && loaded && data.err == nil {
		share := "  " + a.sendHint()
		if screen.TextWidth(keys+share) > width-4 {
			share = "  " + shortcut(sendCI)
		}
		if screen.TextWidth(keys+share) > width-4 && len(a.jobLog.errors) > 0 && a.jobLog.original == nil {
			keys = "jk / gd gf Esc"
			if width >= 41 {
				keys = "jk [e ]e / gd gf Esc"
			}
			if len(a.jobLog.targets) > 1 {
				keys += " [ ]"
			}
		}
		if screen.TextWidth(keys+share) <= width-4 {
			keys += share
		}
	}
	return keys
}

func (a *app) handleJobLogKey(key rune) {
	view := a.jobLog
	if view.original != nil {
		switch key {
		case 27:
			a.toggleFailureDiff()
			return
		case '[', ']':
			return
		}
	}
	if a.zoom.top == &view.top && (key == 27 || key == 'r' || key == '[' || key == ']') {
		a.zoom.top = nil
	}
	switch key {
	case 27:
		delete(a.pages, view.key())
		a.jobLog = nil
		if view.repository {
			a.runs.open = true
		}
		if !a.detailFocus {
			a.reconcileAfterRefresh()
		}
		a.status = message{}
	case 'r':
		if view.original != nil {
			a.reloadHistory()
		}
		delete(a.pages, view.key())
		view.rows, view.width, view.top, view.match = nil, 0, 0, -1
		view.errors, view.errorIndex = nil, -1
		a.status = message{}
	case '[', ']':
		if len(view.targets) < 2 {
			return
		}
		delete(a.pages, view.key())
		step := 1
		if key == '[' {
			step = -1
		}
		view.index = (view.index + step + len(view.targets)) % len(view.targets)
		a.checkChoice = view.target().Key()
		view.rows, view.width, view.top, view.match = nil, 0, 0, -1
		view.errors, view.errorIndex = nil, -1
		a.status = message{}
	case '/':
		a.openPrompt(logSearchPrompt, view.query)
	case 'n', 'N':
		if view.query != "" {
			a.nextLogMatch(key == 'N', false)
		}
	case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
		view.errorIndex, view.match = -1, -1
		view.top = max(0, view.top+scrollOffset(key, max(1, a.height-2-a.logStart())))
	}
}

func (a *app) searchJobLog(query string) {
	a.jobLog.query = query
	a.jobLog.match = -1
	a.status = message{}
	if query != "" {
		a.nextLogMatch(false, true)
	}
}

func (a *app) nextLogMatch(backward, includeCurrent bool) {
	view := a.jobLog
	log := a.pages[view.key()].log
	if len(log.Lines) == 0 || len(view.rows) == 0 {
		return
	}
	start := view.match
	if start < 0 {
		start = view.rows[min(view.top, len(view.rows)-1)].line
	}
	step := 1
	if backward {
		step = -1
	}
	first := 1
	if includeCurrent {
		first = 0
	}
	query := strings.ToLower(view.query)
	for offset := first; offset < len(log.Lines)+first; offset++ {
		line := (start + step*offset + len(log.Lines)) % len(log.Lines)
		// Use the same tab expansion as WrapText. A match can span several rows.
		text := strings.ReplaceAll(log.Lines[line], "\t", "    ")
		offset := strings.Index(strings.ToLower(text), query)
		if offset < 0 {
			continue
		}
		view.errorIndex = -1
		view.match = line
		view.top = view.rowAt(line)
		for i := view.top; i < len(view.rows) && view.rows[i].line == line; i++ {
			size := len(strings.ToLower(view.rows[i].text))
			if offset < size {
				view.top = i
				break
			}
			offset -= size
		}
		number := log.OmittedBefore + line + 1
		a.status = message{fmt.Sprintf("検索結果 · %d行", number), fmt.Sprintf("Match · line %d", number)}
		return
	}
	a.status = message{"ログに一致する行がありません", "No matching log lines"}
}

func (v *jobLogView) rowAt(line int) int {
	index, _ := slices.BinarySearchFunc(v.rows, line, func(row logRow, line int) int {
		return row.line - line
	})
	return index
}

func (v *jobLogView) wrap(log review.JobLog, width int) {
	if v.width == width {
		return
	}
	line := log.FailedLine
	first := len(v.rows) == 0
	if first {
		if v.original == nil {
			v.indexErrors(log)
		}
		if v.errorIndex >= 0 && v.errorIndex < len(v.errors) {
			line = v.errors[v.errorIndex]
		}
	}
	if len(v.rows) > 0 {
		line = v.rows[min(v.top, len(v.rows)-1)].line
	}
	v.width, v.rows = width, v.rows[:0]
	for i, text := range log.Lines {
		for chunk, part := range screen.WrapText(text, width) {
			v.rows = append(v.rows, logRow{line: i, text: part, first: chunk == 0})
		}
	}
	v.top = v.rowAt(max(0, line))
}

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
		msg := a.tr("r 再試行 · ログ取得エラー", "r Retry · Log unavailable")
		if view.original != nil {
			msg = a.tr("r 再試行 · 比較できません", "r Retry · Diff unavailable")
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
	initial := len(view.rows) == 0
	view.wrap(log, max(2, width-textX-2))
	if initial && view.original != nil {
		page := max(1, height-start-2)
		if len(view.rows) <= page {
			view.top = 0
		} else {
			view.top = max(0, view.top-page/3)
			for view.top > 0 && !view.rows[view.top].first && view.rowAt(log.FailedLine)-view.top < page/2 {
				view.top--
			}
		}
	} else if initial && view.errorIndex >= 0 {
		view.top = max(0, view.top-min(2, max(0, height-start-3)))
	}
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
		c.Text(width-2-size, start-1, size, screen.TailText(label, size), style(red, base, true))
		space -= size + 2
	}
	c.Text(left, start-1, space, step, style(yellow, base, false))
	page := max(1, height-2-start)
	view.top = min(view.top, max(0, len(view.rows)-page))
	if view.original != nil {
		c.Text(width-2, start-1, 1, scrollIndicator(view.top, len(view.rows), page), style(link, base, true))
	}
	for i, row := range view.rows[view.top:min(view.top+page, len(view.rows))] {
		y := start + i
		_, isError := slices.BinarySearch(view.errors, row.line)
		bg := base
		tone := muted
		if isError {
			tone = red
		}
		if view.match == row.line {
			bg = selectionBG
			c.Fill(2, y, width-4, 1, style(ink, bg, false))
			c.Text(2, y, 1, "›", style(link, bg, true))
		}
		if row.first {
			markerX := 2
			if view.match == row.line {
				markerX++
			}
			if isError {
				c.Text(markerX, y, 1, "!", style(red, bg, true))
			} else if view.original == nil && log.FailedLine == row.line {
				c.Text(markerX, y, 1, "×", style(red, bg, true))
			}
		}
		if width >= 64 {
			c.Text(textX-2, y, 1, "│", style(rule, bg, false))
		}
		if compactDiff {
			if !row.first && view.match != row.line {
				c.Text(2, y, 1, "↳", style(muted, bg, false))
			}
		} else if row.first {
			c.Text(4, y, digits, fmt.Sprintf("%*d", digits, log.OmittedBefore+row.line+1), style(tone, bg, isError))
		} else {
			c.Text(4, y, 1, "↳", style(muted, bg, false))
		}
		fg := ink
		if view.original != nil {
			switch {
			case strings.HasPrefix(log.Lines[row.line], "+ "):
				fg = green
			case strings.HasPrefix(log.Lines[row.line], "- "):
				fg = red
			case strings.HasPrefix(log.Lines[row.line], "@@"):
				fg = link
			}
		}
		if view.original != nil && a.Theme != "dark" && (fg == green || fg == red) {
			c.Text(textX, y, width-textX-2, row.text, style(ink, bg, view.match == row.line))
			if row.first {
				c.Text(textX, y, 1, log.Lines[row.line][:1], style(fg, bg, true))
			}
		} else {
			c.Text(textX, y, width-textX-2, row.text, style(fg, bg, isError || view.match == row.line))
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
