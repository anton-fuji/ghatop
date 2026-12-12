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

func (a *app) retainWorkflow(previous review.Workflow) {
	pr, _ := a.selectedPR()
	for index, workflow := range pr.WorkflowRuns() {
		if previous.RunID == workflow.RunID && (previous.RunID != 0 || previous.Name == workflow.Name) {
			a.workflowIndex = index
			return
		}
	}
	a.workflowIndex, a.graphTop, a.checksTop, a.boothTop = 0, 0, 0, 0
	a.runReplaced = true
}

func (a *app) cycleWorkflow(key rune) {
	_, index, count := a.currentWorkflow()
	if count > 0 {
		a.runReplaced = false
	}
	if count < 2 {
		return
	}
	change := 1
	if key == '[' {
		change = count - 1
	}
	a.workflowIndex = (index + change) % count
	a.graphTop, a.checksTop, a.boothTop = 0, 0, 0
}

func (a *app) drawChecks(c *screen.Canvas, x, y, width, height int) {
	workflow, index, total := a.currentWorkflow()
	if total == 0 {
		c.Text(x+2, y, width-4, a.tr("チェックなし", "No checks"), style(muted, base, false))
		return
	}
	result, loaded := a.pages[pageKey{tab: checksTab, pr: a.selected, run: workflow.RunID}]
	if loaded && result.err == nil {
		workflow = result.workflow
	}
	label := workflow.Name
	if label == "" {
		label = a.tr("その他のチェック", "Other checks")
	}
	if total > 1 {
		label = fmt.Sprintf("%d/%d  %s", index+1, total, label)
	}
	switch a.checkView {
	case boothPane:
		label = a.tr("実況", "Booth") + "  " + label
	case graphPane:
		label = a.tr("依存図", "Graph") + "  " + label
	}
	c.Text(x+2, y, width-6, label, style(link, base, true))
	if height < 2 {
		return
	}
	notice := a.dependencyNotice(workflow, result, loaded)
	var indicator string
	switch a.checkView {
	case graphPane:
		indicator = a.drawWorkflow(c, x, y+1, width, height-1, workflow, notice)
	default:
		top := &a.checksTop
		var lines []detailLine
		if a.checkView == boothPane {
			top, lines = &a.boothTop, a.boothLines(workflow, width-4)
		} else {
			lines = a.checkLines(workflow, width-4)
		}
		if notice.text != "" {
			lines = append(lines, notice)
		}
		drawDetailRows(c, x, y+1, width, height-1, lines, top)
		indicator = scrollIndicator(*top, len(lines), height-1)
	}
	c.Text(x+width-3, y, 1, indicator, style(link, base, true))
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
		line := detailLine{
			text: job.Name, fg: ink, bold: job.State == review.Failing,
			mark: job.State, outcome: job.Outcome, job: true,
		}
		deps := dependencyNames(job.Needs, names)
		if len(deps) == 0 {
			lines = append(lines, line)
			continue
		}
		needs := "← " + strings.Join(deps, ", ")
		if screen.TextWidth(line.text+"  "+needs) <= width-2 {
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
		return detailLine{text: a.tr("r 依存関係を再取得", "r Retry dependencies"), fg: yellow}
	case workflow.RunID > 0 && a.View.Source == "github":
		return detailLine{text: a.tr("依存関係を読み込み中", "Loading dependencies"), fg: muted}
	default:
		return detailLine{text: a.tr("依存関係の情報なし", "Dependencies unavailable"), fg: muted}
	}
}

func (a *app) drawWorkflow(c *screen.Canvas, x, y, width, height int, workflow review.Workflow, notice detailLine) string {
	if notice.text == "" {
		notice = detailLine{text: a.workflowSummary(workflow.Jobs, width-4), fg: muted}
	}
	c.Text(x+2, y, width-4, notice.text, style(notice.fg, base, false))
	graphY, area := y+1, height-1
	if area < 1 {
		return ""
	}
	if workflow.HasGraph {
		if layout, ok := layoutWorkflow(workflow.Jobs, width-4); ok {
			a.graphTop = min(a.graphTop, max(0, layout.height-area))
			drawGraph(c, x+2, graphY, area, a.graphTop, workflow.Jobs, layout)
			return scrollIndicator(a.graphTop, layout.height, area)
		}
	}
	return a.drawCompactWorkflow(c, x+2, graphY, width-4, area, workflow)
}

func (a *app) commentary(workflow review.Workflow) string {
	if failed, skipped, ok := skippedLeg(workflow.Jobs); ok {
		return fmt.Sprintf(a.tr("%s に赤旗。バトン先の %s はスキップ。", "Red flag at %s. Next leg %s was skipped."), failed.Name, skipped.Name)
	}
	firstFailure := ""
	pending, passed, skipped, unknown := 0, 0, 0, 0
	for _, job := range workflow.Jobs {
		switch {
		case job.State == review.Failing:
			if firstFailure == "" {
				firstFailure = job.Name
			}
		case strings.EqualFold(job.Outcome, "skipped"):
			skipped++
		case job.State == review.Passing:
			passed++
		case job.State == review.Pending:
			pending++
		default:
			unknown++
		}
	}
	switch {
	case firstFailure != "":
		return fmt.Sprintf(a.tr("%s に赤旗。ここが最初の観戦ポイント。", "Red flag at %s. That's the replay to watch."), firstFailure)
	case pending > 0:
		return fmt.Sprintf(a.tr("まだレース中。%d ジョブの結果待ち。", "Still on the track. %d jobs without a finish time."), pending)
	case unknown > 0:
		return fmt.Sprintf(a.tr("速報がまだ届いていない区間が %d あります。", "The booth is missing results for %d legs."), unknown)
	case passed > 0 && skipped > 0:
		return fmt.Sprintf(a.tr("%d ジョブがゴール、%d ジョブは出走見送り。", "%d jobs finished. %d stayed on the bench."), passed, skipped)
	case passed > 0:
		return fmt.Sprintf(a.tr("%d/%d ジョブ完走。ゴールで拍手。", "%d/%d jobs across the line. Cue the applause."), passed, len(workflow.Jobs))
	default:
		return a.tr("実況席は準備完了。走るジョブを待っています。", "The booth is ready. Waiting for a job to take the track.")
	}
}

func skippedLeg(jobs []review.Job) (review.Job, review.Job, bool) {
	failing := map[string]review.Job{}
	for _, job := range jobs {
		if job.State == review.Failing {
			failing[job.ID] = job
		}
	}
	for _, job := range jobs {
		if !strings.EqualFold(job.Outcome, "skipped") {
			continue
		}
		for _, need := range job.Needs {
			if failed, ok := failing[need]; ok {
				return failed, job, true
			}
		}
	}
	return review.Job{}, review.Job{}, false
}

func (a *app) boothLines(workflow review.Workflow, width int) []detailLine {
	var lines []detailLine
	for _, job := range boothHighlights(workflow.Jobs) {
		mark, color := jobMark(job)
		label := mark + " " + screen.TailText(job.Name, width-2)
		lines = append(lines, detailLine{text: label, fg: color, bold: true})
	}
	for _, row := range screen.WrapWords(a.commentary(workflow), width) {
		lines = append(lines, detailLine{text: row, fg: ink})
	}
	return lines
}

func boothHighlights(jobs []review.Job) []review.Job {
	if failed, skipped, ok := skippedLeg(jobs); ok {
		return []review.Job{failed, skipped}
	}
	for _, job := range jobs {
		if job.State == review.Failing {
			return []review.Job{job}
		}
	}
	return nil
}

func (a *app) drawCompactWorkflow(c *screen.Canvas, x, y, width, height int, workflow review.Workflow) string {
	names := map[string]string{}
	for _, job := range workflow.Jobs {
		names[job.ID] = job.Name
	}
	jobs := append([]review.Job(nil), workflow.Jobs...)
	if depth, ok := jobDepths(jobs); ok {
		slices.SortStableFunc(jobs, func(a, b review.Job) int { return depth[a.ID] - depth[b.ID] })
	}
	type row struct {
		name  string
		mark  string
		color int
	}
	var rows []row
	for _, job := range jobs {
		mark, color := jobMark(job)
		rows = append(rows, row{name: job.Name, mark: mark, color: color})
		for _, need := range job.Needs {
			name := names[need]
			if name == "" {
				name = need
			}
			rows = append(rows, row{name: "↑  " + name, color: muted})
		}
	}
	a.graphTop = min(a.graphTop, max(0, len(rows)-height))
	for i, row := range rows[a.graphTop:min(len(rows), a.graphTop+height)] {
		c.Text(x, y+i, 1, row.mark, style(row.color, base, true))
		c.Text(x+2, y+i, width-2, row.name, style(ink, base, false))
	}
	return scrollIndicator(a.graphTop, len(rows), height)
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

func jobDepths(jobs []review.Job) (map[string]int, bool) {
	byID := make(map[string]review.Job, len(jobs))
	for _, job := range jobs {
		byID[job.ID] = job
	}
	depth := make(map[string]int, len(jobs))
	var visit func(string) (int, bool)
	visit = func(id string) (int, bool) {
		if level, found := depth[id]; found {
			return level, level >= 0
		}
		job, found := byID[id]
		if !found {
			return 0, false
		}
		depth[id] = -1
		level := 0
		for _, need := range job.Needs {
			parent, ok := visit(need)
			if !ok {
				return 0, false
			}
			level = max(level, parent+1)
		}
		depth[id] = level
		return level, true
	}
	for _, job := range jobs {
		if _, ok := visit(job.ID); !ok {
			return nil, false
		}
	}
	return depth, true
}

type point struct{ x, y int }

type graphLayout struct {
	pos         map[string]point
	lines       map[point]uint8
	arrows      map[point]bool
	height, box int
}

func layoutWorkflow(jobs []review.Job, width int) (graphLayout, bool) {
	depth, ok := jobDepths(jobs)
	if !ok || len(jobs) == 0 {
		return graphLayout{}, false
	}
	var columns [][]review.Job
	for _, job := range jobs {
		level := depth[job.ID]
		for len(columns) <= level {
			columns = append(columns, nil)
		}
		columns[level] = append(columns[level], job)
	}
	gaps := make([]int, len(columns))
	maxJobs := 0
	for i, column := range columns {
		maxJobs = max(maxJobs, len(column))
		for _, job := range column {
			for _, need := range job.Needs {
				if depth[need]+1 != i {
					return graphLayout{}, false
				}
				gaps[i]++
			}
		}
	}
	padding := 0
	for i := 1; i < len(gaps); i++ {
		if len(columns[i-1]) == 1 || len(columns[i]) == 1 {
			gaps[i] = 5
		} else {
			gaps[i] = max(3, gaps[i]+1)
		}
		padding += gaps[i]
	}
	box := min(27, (width-padding)/len(columns))
	if box < 11 {
		return graphLayout{}, false
	}
	layout := graphLayout{
		pos: make(map[string]point, len(jobs)), lines: map[point]uint8{}, arrows: map[point]bool{},
		height: maxJobs*2 - 1, box: box,
	}
	offset := 0
	for i, column := range columns {
		offset += gaps[i]
		for j, job := range column {
			layout.pos[job.ID] = point{offset, maxJobs - len(column) + j*2}
		}
		offset += box
	}
	for i, column := range columns {
		lane := 0
		for _, job := range column {
			target := layout.pos[job.ID]
			for _, need := range job.Needs {
				source := layout.pos[need]
				lane++
				track := source.x + box - 1 + lane
				if len(columns[i-1]) == 1 || len(column) == 1 {
					track = source.x + box + gaps[i]/2
				}
				start := point{source.x + box - 1, source.y}
				a := point{track, source.y}
				b := point{track, target.y}
				end := point{target.x, target.y}
				layout.segment(start, a)
				layout.segment(a, b)
				layout.segment(b, end)
				layout.arrows[point{target.x - 1, target.y}] = true
			}
		}
	}
	return layout, true
}

const (
	up uint8 = 1 << iota
	down
	left
	right
)

func (layout graphLayout) segment(from, to point) {
	for from.x < to.x {
		layout.lines[from] |= right
		from.x++
		layout.lines[from] |= left
	}
	for from.y < to.y {
		layout.lines[from] |= down
		from.y++
		layout.lines[from] |= up
	}
	for from.y > to.y {
		layout.lines[from] |= up
		from.y--
		layout.lines[from] |= down
	}
}

func drawGraph(c *screen.Canvas, x, y, height, top int, jobs []review.Job, layout graphLayout) {
	glyphs := [...]string{" ", "│", "│", "│", "─", "┘", "┐", "┤", "─", "└", "┌", "├", "─", "┴", "┬", "┼"}
	for location, mask := range layout.lines {
		if row := location.y - top; row >= 0 && row < height {
			glyph := glyphs[mask]
			if layout.arrows[location] {
				glyph = "›"
			}
			c.Text(x+location.x, y+row, 1, glyph, style(rule, base, false))
		}
	}
	for _, job := range jobs {
		location := layout.pos[job.ID]
		row := location.y - top
		if row < 0 || row >= height {
			continue
		}
		mark, color := jobMark(job)
		c.Fill(x+location.x, y+row, layout.box, 1, style(ink, chrome, false))
		c.Text(x+location.x+1, y+row, 1, mark, style(color, chrome, true))
		c.Text(x+location.x+3, y+row, layout.box-4, job.Name, style(ink, chrome, true))
	}
}
