package reviewui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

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
	targets []review.CIFailure
	index   int
	top     int
	width   int
	rows    []logRow
	query   string
	match   int
}

func (v *jobLogView) target() review.CIFailure { return v.targets[v.index] }

func (v *jobLogView) key() pageKey {
	target := v.target()
	return pageKey{tab: jobLogTab, pr: target.PRNumber, run: target.Check.RunID, job: target.Key()}
}

func (a *app) canOpenJobLog() bool {
	return a.detailFocus && a.tab == checksTab && a.checkView != boothPane
}

func (a *app) hasCheckJobs() bool {
	workflow, _, _, _, _ := a.displayWorkflow()
	return len(a.checkJobs(workflow)) > 0
}

func (a *app) jobLogHints(width int) string {
	keys := a.tr("jk スクロール  / 検索  n/N 次/前  Esc 戻る", "jk Scroll  / Find  n/N Match  Esc Back")
	if width < 65 {
		keys = "jk / nN Esc"
	}
	if len(a.jobLog.targets) > 1 {
		keys += "  [ ]"
	}
	if a.Agent != "" {
		share := a.tr("  Space+c 共有", "  Space+c Send")
		if screen.TextWidth(keys+share) > width-4 {
			share = "  Space+c"
		}
		keys += share
	}
	return keys
}

type checkJob struct {
	id       string
	failures []review.CIFailure
}

func (a *app) checkJobs(workflow review.Workflow) []checkJob {
	if a.runReplaced || (a.View.Source != "github" && a.View.Source != "demo") {
		return nil
	}
	pr, ok := a.selectedPR()
	if !ok {
		return nil
	}
	var jobs []checkJob
	for _, job := range workflow.Jobs {
		pr.Checks = job.Checks
		failures := review.CIFailures([]review.PR{pr})
		if a.View.Source == "github" {
			failures = slices.DeleteFunc(failures, func(f review.CIFailure) bool {
				return f.Check.RunID <= 0 || f.Check.JobID <= 0
			})
		}
		if len(failures) > 0 {
			jobs = append(jobs, checkJob{id: job.ID, failures: failures})
		}
	}
	return jobs
}

func (a *app) chosenCheckJob(jobs []checkJob) (int, int) {
	if a.checkChoice != "" {
		for index, job := range jobs {
			if member := slices.IndexFunc(job.failures, func(f review.CIFailure) bool {
				return f.Key() == a.checkChoice
			}); member >= 0 {
				return index, member
			}
		}
	}
	return 0, 0
}

func (a *app) chosenCheckID(workflow review.Workflow) string {
	jobs := a.checkJobs(workflow)
	if len(jobs) == 0 {
		return ""
	}
	index, _ := a.chosenCheckJob(jobs)
	return jobs[index].id
}

func (a *app) moveCheckJob(key rune) {
	workflow, _, _, _, _ := a.displayWorkflow()
	jobs := a.checkJobs(workflow)
	if len(jobs) == 0 {
		return
	}
	index, _ := a.chosenCheckJob(jobs)
	step := 1
	if key == '{' {
		step = -1
	}
	a.checkChoice = jobs[(index+step+len(jobs))%len(jobs)].failures[0].Key()
	a.revealCheck = true
}

func (a *app) openJobLog() {
	workflow, _, _, _, _ := a.displayWorkflow()
	jobs := a.checkJobs(workflow)
	if len(jobs) == 0 {
		if a.runReplaced {
			return
		}
		if len(workflow.Jobs) > 0 && a.View.Source == "github" {
			a.status = message{"この実行に開ける失敗ログがありません", "No failed job log available for this run"}
		}
		return
	}
	index, member := a.chosenCheckJob(jobs)
	a.checkChoice = jobs[index].failures[member].Key()
	a.jobLog = &jobLogView{targets: jobs[index].failures, index: member, match: -1}
	a.status = message{}
}

func (a *app) handleJobLogKey(key rune) {
	view := a.jobLog
	switch key {
	case 27:
		delete(a.pages, view.key())
		a.jobLog = nil
		a.status = message{}
	case 'r':
		delete(a.pages, view.key())
		view.rows, view.width, view.top, view.match = nil, 0, 0, -1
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
		a.status = message{}
	case '/':
		a.openPrompt(logSearchPrompt, view.query)
	case 'n', 'N':
		if view.query != "" {
			a.nextLogMatch(key == 'N', false)
		}
	case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
		view.top = max(0, view.top+scrollOffset(key, max(1, a.height-2-logBodyTop)))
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
		if !strings.Contains(strings.ToLower(log.Lines[line]), query) {
			continue
		}
		view.match = line
		view.top = view.rowAt(line)
		for i := view.top; i < len(view.rows) && view.rows[i].line == line; i++ {
			if strings.Contains(strings.ToLower(view.rows[i].text), query) {
				view.top = i
				break
			}
		}
		a.status = message{fmt.Sprintf("検索結果 · %d行", line+1), fmt.Sprintf("Match · line %d", line+1)}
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
	label := fmt.Sprintf("%s  #%d", a.tr("ジョブログ", "Job log"), target.PRNumber)
	if len(view.targets) > 1 {
		label += fmt.Sprintf("  %d/%d", view.index+1, len(view.targets))
	}
	if width >= 64 && target.Check.RunID > 0 {
		label += fmt.Sprintf(a.tr("  ·  実行 %d", "  ·  Run %d"), target.Check.RunID)
	}
	c.Text(2, 2, width-4, label, style(link, base, true))
	c.Text(2, 3, width-4, screen.TailText(target.Check.Name, width-4), style(ink, base, true))
	data, loaded := a.pages[view.key()]
	switch {
	case !loaded:
		c.Text(2, 4, width-4, a.tr("ログを読み込み中", "Loading job log"), style(muted, base, false))
		return
	case data.err != nil:
		c.Text(2, 4, width-4, a.tr("r 再試行 · ログ取得エラー", "r Retry · Log unavailable"), style(yellow, base, true))
		for i, row := range screen.WrapWords(data.err.Error(), width-4) {
			if logBodyTop+i >= height-2 {
				break
			}
			c.Text(2, logBodyTop+i, width-4, row, style(muted, base, false))
		}
		return
	case len(data.log.Lines) == 0:
		c.Text(2, 4, width-4, a.tr("ログなし", "No log output"), style(muted, base, false))
		return
	}
	log := data.log
	step := log.FailedStep
	if step == "" {
		step = a.tr("出力", "Output")
	}
	if log.Truncated {
		flag := a.tr("途中省略", "Truncated")
		c.Text(width-screen.TextWidth(flag)-2, 2, screen.TextWidth(flag), flag, style(yellow, base, true))
	}
	c.Text(2, 4, width-4, step, style(yellow, base, false))
	digits := len(strconv.Itoa(len(log.Lines)))
	textX := digits + 6
	view.wrap(log, max(2, width-textX-2))
	page := max(1, height-2-logBodyTop)
	view.top = min(view.top, max(0, len(view.rows)-page))
	for i, row := range view.rows[view.top:min(view.top+page, len(view.rows))] {
		y := logBodyTop + i
		bg := base
		if view.match == row.line {
			bg = selectionBG
			c.Fill(2, y, width-4, 1, style(ink, bg, false))
			c.Text(2, y, 1, "›", style(link, bg, true))
		} else if log.FailedLine == row.line && row.first {
			c.Text(2, y, 1, "×", style(red, bg, true))
		}
		if row.first {
			c.Text(4, y, digits, fmt.Sprintf("%*d", digits, row.line+1), style(muted, bg, false))
		} else {
			c.Text(4, y, 1, "↳", style(muted, bg, false))
		}
		c.Text(textX, y, width-textX-2, row.text, style(ink, bg, false))
	}
}
