package reviewui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) currentWorkflow() (review.Workflow, int, int) {
	pr, _ := a.selectedPR()
	workflows := pr.WorkflowRuns()
	if len(workflows) > 0 {
		index := min(a.workflowIndex, len(workflows)-1)
		return workflows[index], index, len(workflows)
	}
	return review.Workflow{}, 0, 0
}

// Pick once, before the first visit. Subsequent visits respect manual selection
// and refresh keeps tracking the same run even after it turns green.
func (a *app) chooseInitialWorkflow() {
	if a.workflowChosen || a.runReplaced {
		return
	}
	pr, _ := a.selectedPR()
	runs := pr.WorkflowRuns()
	if len(runs) == 0 {
		return
	}
	a.workflowChosen = true
	for i, run := range runs {
		if slices.ContainsFunc(run.Jobs, func(j review.Job) bool { return j.State == review.Failing }) {
			a.workflowIndex = i
			return
		}
	}
}

func (a *app) retainWorkflow(previous review.Workflow) {
	pr, _ := a.selectedPR()
	for index, workflow := range pr.WorkflowRuns() {
		if previous.RunID == workflow.RunID && (previous.RunID != 0 || previous.Name == workflow.Name) {
			a.workflowIndex = index
			return
		}
	}
	a.replay = replayState{}
	a.workflowIndex, a.graphTop, a.checksTop = 0, 0, 0
	a.checkChoice, a.revealCheck = "", false
	a.historyTop = 0
	a.runReplaced = true
}

func (a *app) cycleWorkflow(key rune) {
	_, index, count := a.currentWorkflow()
	if count > 0 {
		a.workflowChosen = true
		a.runReplaced = false
	}
	if count < 2 {
		return
	}
	change := 1
	if key == '[' {
		change = count - 1
	}
	a.replay = replayState{}
	a.local = detailSearch{}
	a.workflowIndex = (index + change) % count
	a.historyTop = 0
	a.graphTop, a.checksTop = 0, 0
	a.checkChoice, a.revealCheck = "", false
}

func (a *app) displayWorkflow() (review.Workflow, int, int, pageData, bool) {
	workflow, index, total := a.currentWorkflow()
	result, loaded := a.pages[pageKey{tab: checksTab, pr: a.selected, run: workflow.RunID}]
	if workflow.RunID > 0 && loaded && result.err == nil {
		workflow = result.workflow
	}
	return workflow, index, total, result, loaded
}

func (a *app) drawChecks(c *screen.Canvas, x, y, width, height int) {
	workflow, index, total, result, loaded := a.displayWorkflow()
	if total == 0 {
		c.Text(x+2, y, width-4, a.label(noChecks), style(muted, base, false))
		return
	}
	label := workflow.Name
	if label == "" {
		label = a.tr("その他のチェック", "Other checks")
	}
	if total > 1 {
		label = fmt.Sprintf("%d/%d  %s", index+1, total, label)
	}
	mode := a.checkPaneLabel()
	shift := 0
	if mode != "" {
		if width >= 44 {
			mode = " " + mode + " "
		}
		chipWidth := screen.TextWidth(mode)
		shift = chipWidth + 2
		c.Text(x+2, y, chipWidth, mode, style(link, active, true))
	}
	labelWidth := width - 6 - shift
	if a.checkView == historyPane && height > 1 && labelWidth >= 14 {
		if at := a.pages[a.historyKey(workflow)].historyAt; !at.IsZero() {
			stamp := a.historyStamp(at, labelWidth)
			size := screen.TextWidth(stamp)
			labelWidth -= size + 1
			c.Text(x+width-4-size, y, size, stamp, style(muted, base, false))
		}
	}
	if a.detailFocus && a.checkView == graphPane && width >= 46 && a.chosenCheckID(workflow) != "" {
		hint := a.label(openLogHint)
		hintWidth := screen.TextWidth(hint)
		labelWidth -= hintWidth + 2
		c.Text(x+width-4-hintWidth, y, hintWidth, hint, style(link, base, true))
	}
	c.Text(x+2+shift, y, labelWidth, label, style(ink, base, true))
	if height == 1 && a.checkView == historyPane {
		c.Fill(x, y, width, 1, style(ink, base, false))
		a.drawHistory(c, x, y, width, 1, workflow)
		return
	}
	if height < 2 {
		return
	}
	if a.checkView == historyPane {
		a.drawHistory(c, x, y+1, width, height-1, workflow)
		return
	}
	if a.checkView == replayPane {
		a.renderReplay(c, x, y+1, width, height-1, workflow)
		return
	}
	notice := a.dependencyNotice(workflow, result, loaded)
	var indicator string
	switch a.checkView {
	case graphPane:
		indicator = a.drawWorkflow(c, x, y+1, width, height-1, workflow, notice)
	default:
		top := &a.checksTop
		lines := a.checkLines(workflow, width-4)
		if a.local.query != "" {
			a.revealSearchJob(workflow, top, height-1, width)
		}
		selected := a.chosenCheckID(workflow)
		if selected != "" {
			for i := range lines {
				if lines[i].jobID == selected {
					lines[i].selected = true
					if a.detailFocus {
						lines[i].action = a.label(openLogHint)
					}
					break
				}
			}
		}
		if a.revealCheck {
			if row := slices.IndexFunc(lines, func(line detailLine) bool { return line.selected }); row >= 0 {
				revealRow(top, row, height-1)
			}
		}
		if notice.text != "" {
			lines = append(lines, notice)
		}
		a.drawDetailRows(c, x, y+1, width, height-1, lines, top)
		if a.checkView == summaryPane && a.detailFocus {
			used := 1 + len(lines)
			a.inlineWorkflow(c, x, y+used, width, height-used, workflow)
		}
		indicator = scrollIndicator(*top, len(lines), height-1)
	}
	a.revealCheck = false
	c.Text(x+width-3, y, 1, indicator, style(link, base, true))
}

func revealRow(top *int, row, height int) {
	if row < *top || row >= *top+height {
		*top = row
	}
}

func checkPriority(job review.Job) int {
	switch {
	case job.State == review.Failing:
		return 0
	case strings.EqualFold(job.Outcome, "skipped"):
		return 1
	case job.State == review.Pending:
		return 2
	case job.State == "":
		return 3
	default:
		return 4
	}
}

func (a *app) checkLines(workflow review.Workflow, width int) []detailLine {
	jobs := slices.Clone(workflow.Jobs)
	slices.SortStableFunc(jobs, func(a, b review.Job) int { return checkPriority(a) - checkPriority(b) })
	names := make(map[string]string, len(jobs))
	for _, job := range jobs {
		names[job.ID] = job.Name
	}

	lines := []detailLine{{text: a.workflowSummary(jobs, width), fg: muted}}
	for _, job := range jobs {
		a.local.add(len(lines), job.Name, job.ID)
		line := detailLine{
			jobID: job.ID, text: job.Name, fg: ink, bold: job.State == review.Failing,
			mark: job.State, outcome: job.Outcome, job: true, changed: a.jobChanged(job),
			running: a.runningJob(job), previous: a.previousMark(job),
		}
		deps := dependencyNames(job.Needs, names)
		if len(deps) == 0 {
			lines = append(lines, line)
			continue
		}
		needs := "← " + strings.Join(deps, ", ")
		if screen.TextWidth(line.text+"  "+needs) <= width-2 {
			line.dependency = needs
			line.text += "  " + needs
			lines = append(lines, line)
			continue
		}
		lines = append(lines, line)
		for i, row := range screen.WrapWords(needs, width-3) {
			indent := "   "
			if i == 0 {
				indent = "  "
			}
			lines = append(lines, detailLine{text: indent + row, fg: muted})
		}
	}
	return lines
}

func dependencyNames(needs []string, names map[string]string) []string {
	deps := make([]string, 0, len(needs))
	for _, need := range needs {
		name := names[need]
		if name == "" {
			name = need
		}
		deps = append(deps, name)
	}
	return deps
}

func (a *app) workflowSummary(jobs []review.Job, width int) string {
	checks := make([]review.Check, 0, len(jobs))
	counts := map[string]int{}
	for _, job := range jobs {
		checks = append(checks, review.Check{State: job.State, Outcome: job.Outcome})
		mark, _ := jobMark(job)
		counts[mark]++
	}
	label := a.checkSummary(checks)
	if screen.TextWidth(label) <= width {
		return label
	}
	var compact []string
	for _, mark := range []string{"×", "−", "○", "?", "✓"} {
		if count := counts[mark]; count > 0 {
			compact = append(compact, fmt.Sprintf("%s%d", mark, count))
		}
	}
	return strings.Join(compact, "  ")
}

func (a *app) dependencyNotice(workflow review.Workflow, result pageData, loaded bool) detailLine {
	switch {
	case workflow.HasGraph:
		return detailLine{}
	case loaded && result.err != nil:
		return detailLine{text: a.bind.prs.hints(a.tr("r 依存関係を再取得", "r Retry dependencies")), fg: yellow}
	case workflow.RunID > 0 && a.View.Source == "github":
		return detailLine{text: a.tr("依存関係を読み込み中", "Loading dependencies"), fg: muted}
	default:
		return detailLine{text: a.tr("依存関係の情報なし", "Dependencies unavailable"), fg: muted}
	}
}

func jobMark(job review.Job) (string, int) {
	switch {
	case strings.EqualFold(job.Outcome, "skipped"):
		return "−", muted
	case job.State == "":
		return "?", muted
	default:
		return stateMark(job.State), stateColor(job.State)
	}
}

type checkCounts struct {
	failed, pending, passed, skipped, unknown int
}

func (c *checkCounts) add(checks []review.Check) {
	for _, check := range checks {
		switch {
		case strings.EqualFold(check.Outcome, "skipped"):
			c.skipped++
		case check.State == review.Failing:
			c.failed++
		case check.State == review.Pending:
			c.pending++
		case check.State == review.Passing:
			c.passed++
		default:
			c.unknown++
		}
	}
}

type checkCountRow struct {
	mark, label string
	fg, n       int
}

func (a *app) countRows(c checkCounts) []checkCountRow {
	rows := []checkCountRow{
		{"×", stateLabel(a, review.Failing), red, c.failed},
		{"○", stateLabel(a, review.Pending), yellow, c.pending},
		{"✓", stateLabel(a, review.Passing), green, c.passed},
		{"−", a.label(skippedLabel), muted, c.skipped},
	}
	if c.unknown > 0 {
		rows = append(rows, checkCountRow{"?", a.label(unknownLabel), muted, c.unknown})
	}
	return rows
}

func (a *app) checkSummary(checks []review.Check) string {
	var counts checkCounts
	counts.add(checks)
	var summary []string
	for _, row := range a.countRows(counts) {
		if row.n > 0 {
			summary = append(summary, fmt.Sprintf("%d %s", row.n, row.label))
		}
	}
	return strings.Join(summary, "  /  ")
}

func stateColor(state review.Filter) int {
	switch state {
	case review.Failing:
		return red
	case review.Passing:
		return green
	default:
		return yellow
	}
}

func stateMark(state review.Filter) string {
	switch state {
	case review.Failing:
		return "×"
	case review.Passing:
		return "✓"
	default:
		return "○"
	}
}
