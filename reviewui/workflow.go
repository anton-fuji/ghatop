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
	a.checkChoice, a.revealCheck = "", false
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
		c.Text(x+2, y, width-4, a.tr("チェックなし", "No checks"), style(muted, base, false))
		return
	}
	label := workflow.Name
	if label == "" {
		label = a.tr("その他のチェック", "Other checks")
	}
	if total > 1 {
		label = fmt.Sprintf("%d/%d  %s", index+1, total, label)
	}
	mode := ""
	switch a.checkView {
	case boothPane:
		mode = a.tr("実況", "Booth")
	case graphPane:
		mode = a.tr("依存図", "Graph")
	}
	shift := 0
	if mode != "" {
		if width >= 44 {
			mode = " " + mode + " "
		}
		chipWidth := screen.TextWidth(mode)
		shift = chipWidth + 2
		c.Text(x+2, y, chipWidth, mode, style(link, active, true))
	}
	c.Text(x+2+shift, y, width-6-shift, label, style(ink, base, true))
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
			if a.revealCheck {
				if row := slices.IndexFunc(lines, func(line detailLine) bool { return line.selected }); row >= 0 {
					revealRow(top, row, height-1)
				}
			}
		}
		if notice.text != "" {
			lines = append(lines, notice)
		}
		drawDetailRows(c, x, y+1, width, height-1, lines, top)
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
	selected := a.chosenCheckID(workflow)
	for _, job := range jobs {
		line := detailLine{
			text: job.Name, fg: ink, bold: job.State == review.Failing,
			mark: job.State, outcome: job.Outcome, job: true,
			selected: selected != "" && job.ID == selected,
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
		if layout, ok := layoutWorkflow(workflow.Jobs, width-4, area); ok {
			selected := a.chosenCheckID(workflow)
			if pos, ok := layout.pos[selected]; a.revealCheck && ok {
				revealRow(&a.graphTop, pos.y, area)
			}
			a.graphTop = min(a.graphTop, max(0, layout.height-area))
			drawGraph(c, x+2+(width-4-layout.width)/2, graphY, area, a.graphTop, workflow.Jobs, layout, a.tr("ステージ", "Stage"), selected)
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
		name     string
		mark     string
		color    int
		owner    review.Job
		selected bool
	}
	var rows []row
	selected := a.chosenCheckID(workflow)
	for _, job := range jobs {
		mark, color := jobMark(job)
		rows = append(rows, row{name: job.Name, mark: mark, color: color, selected: selected != "" && job.ID == selected})
		for _, need := range job.Needs {
			name := names[need]
			if name == "" {
				name = need
			}
			rows = append(rows, row{name: "↑  " + name, color: muted, owner: job})
		}
	}
	if len(rows) == 0 || height < 1 {
		return ""
	}
	if a.revealCheck {
		if index := slices.IndexFunc(rows, func(row row) bool { return row.selected }); index >= 0 {
			revealRow(&a.graphTop, index, max(1, height-1))
		}
	}
	limit := max(0, len(rows)-height)
	if height > 1 && rows[limit].owner.ID != "" {
		limit++
	}
	a.graphTop = min(a.graphTop, limit)
	if owner := rows[a.graphTop].owner; height > 1 && owner.ID != "" {
		mark, color := jobMark(owner)
		c.Fill(x, y, width, 1, style(ink, chrome, false))
		c.Text(x, y, 1, mark, style(color, chrome, true))
		c.Text(x+2, y, width-2, screen.TailText(owner.Name, width-2), style(ink, chrome, true))
		y++
		height--
	}
	for i, row := range rows[a.graphTop:min(len(rows), a.graphTop+height)] {
		fg, bg := ink, base
		if row.selected {
			bg = selectionBG
			c.Fill(x, y+i, width, 1, style(ink, bg, false))
			c.Text(x+1, y+i, 1, "›", style(link, bg, true))
		}
		c.Text(x, y+i, 1, row.mark, style(row.color, bg, true))
		if row.owner.ID != "" {
			fg = muted
		}
		c.Text(x+2, y+i, width-2, row.name, style(fg, bg, row.selected))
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
	pos                map[string]point
	lines              wireCells
	arrows, crossings  map[point]bool
	stages             []int
	width, height, box int
	framed             bool
}

type wireCells map[point]uint8

type wirePart struct {
	source, target string
	direction      uint8
}

func layoutWorkflow(jobs []review.Job, width, viewport int) (graphLayout, bool) {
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
	box := min(29, (width-padding)/len(columns))
	if box < 11 {
		return graphLayout{}, false
	}
	framed := box >= 17 && viewport >= 11
	if !framed && slices.ContainsFunc(jobs, func(job review.Job) bool {
		return screen.TextWidth(job.Name) > box-4
	}) {
		return graphLayout{}, false
	}
	pitch, nodeRows, stageRows := 2, 1, 0
	if framed {
		pitch, nodeRows, stageRows = 4, 3, 1
	}
	layout := graphLayout{
		pos: make(map[string]point, len(jobs)), lines: wireCells{}, arrows: map[point]bool{},
		crossings: map[point]bool{}, framed: framed,
		width: len(columns)*box + padding, height: stageRows + (maxJobs-1)*pitch + nodeRows, box: box,
	}
	offset := 0
	for i, column := range columns {
		offset += gaps[i]
		if framed {
			layout.stages = append(layout.stages, offset)
		}
		for j, job := range column {
			row := stageRows + (nodeRows-1)/2 + (maxJobs-len(column))*pitch/2 + j*pitch
			layout.pos[job.ID] = point{offset, row}
		}
		offset += box
	}
	occupied := make(map[point][]wirePart)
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
				wire := wireCells{}
				wire.segment(start, a)
				wire.segment(a, b)
				wire.segment(b, end)
				if !layout.addWire(wire, need, job.ID, occupied) {
					return graphLayout{}, false
				}
				layout.arrows[point{target.x - 1, target.y}] = true
			}
		}
	}
	return layout, true
}

func (layout graphLayout) addWire(wire wireCells, source, target string, occupied map[point][]wirePart) bool {
	for location, direction := range wire {
		for _, part := range occupied[location] {
			if part.source == source || part.target == target {
				continue
			}
			// An unrelated wire may cross a straight section, but it must not
			// run on top of another wire or pass through a junction.
			if direction == up|down && part.direction == left|right ||
				direction == left|right && part.direction == up|down {
				layout.crossings[location] = true
			} else {
				return false
			}
		}
		layout.lines[location] |= direction
		occupied[location] = append(occupied[location], wirePart{source, target, direction})
	}
	return true
}

const (
	up uint8 = 1 << iota
	down
	left
	right
)

func (wire wireCells) segment(from, to point) {
	for from.x < to.x {
		wire[from] |= right
		from.x++
		wire[from] |= left
	}
	for from.y < to.y {
		wire[from] |= down
		from.y++
		wire[from] |= up
	}
	for from.y > to.y {
		wire[from] |= up
		from.y--
		wire[from] |= down
	}
}

func drawGraph(c *screen.Canvas, x, y, height, top int, jobs []review.Job, layout graphLayout, stageLabel, selected string) {
	glyphs := [...]string{" ", "│", "│", "│", "─", "┘", "┐", "┤", "─", "└", "┌", "├", "─", "┴", "┬", "┼"}
	if top == 0 {
		for stage, col := range layout.stages {
			label := fmt.Sprintf("%s %d", stageLabel, stage+1)
			c.Text(x+col, y, layout.box, label, style(muted, base, true))
		}
	}
	for location, mask := range layout.lines {
		if row := location.y - top; row >= 0 && row < height {
			glyph, tone := glyphs[mask], wire
			if layout.crossings[location] {
				glyph = "╪"
			}
			if layout.arrows[location] {
				glyph, tone = "›", muted
			}
			c.Text(x+location.x, y+row, 1, glyph, style(tone, base, false))
		}
	}
	ruleLine := strings.Repeat("─", layout.box-2)
	upper, lower := "╭"+ruleLine+"╮", "╰"+ruleLine+"╯"
	for _, job := range jobs {
		location := layout.pos[job.ID]
		row, col := location.y-top, x+location.x
		mark, color := jobMark(job)
		focused := selected != "" && job.ID == selected
		if !layout.framed {
			if row >= 0 && row < height {
				bg := chrome
				if focused {
					bg = selectionBG
				}
				c.Fill(col, y+row, layout.box, 1, style(ink, bg, false))
				if focused {
					c.Text(col, y+row, 1, "›", style(link, bg, true))
				}
				c.Text(col+1, y+row, 1, mark, style(color, bg, true))
				c.Text(col+3, y+row, layout.box-4, job.Name, style(ink, bg, true))
			}
			continue
		}

		bg, border := chrome, rule
		if job.State == review.Failing {
			bg, border = active, red
		}
		if focused {
			bg = selectionBG
		}
		edgeStyle := style(border, bg, false)
		if row-1 >= 0 && row-1 < height {
			c.Text(col, y+row-1, layout.box, upper, edgeStyle)
		}
		if row+1 >= 0 && row+1 < height {
			c.Text(col, y+row+1, layout.box, lower, edgeStyle)
		}
		if row >= 0 && row < height {
			start, end := "│", "│"
			if layout.lines[location]&left != 0 {
				start = "┤"
			}
			if layout.lines[point{location.x + layout.box - 1, location.y}]&right != 0 {
				end = "├"
			}
			c.Fill(col+1, y+row, layout.box-2, 1, style(ink, bg, false))
			c.Text(col, y+row, 1, start, edgeStyle)
			c.Text(col+layout.box-1, y+row, 1, end, edgeStyle)
			c.Text(col+1, y+row, 1, mark, style(color, bg, true))
			if focused {
				c.Text(col+2, y+row, 1, "›", style(link, bg, true))
			}
			c.Text(col+3, y+row, layout.box-4, screen.TailText(job.Name, layout.box-4), style(ink, bg, true))
		}
	}
}
