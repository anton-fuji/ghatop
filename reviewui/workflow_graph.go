package reviewui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/internal/workflowgraph"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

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
		if layout, ok := workflowgraph.Build(workflow.Jobs, width-4, area); ok {
			if a.local.query != "" {
				for _, job := range workflow.Jobs {
					a.local.add(layout.Positions[job.ID].Y, job.Name, job.ID)
				}
				a.revealSearchJob(workflow, &a.graphTop, area, width)
			}
			selected := a.chosenCheckID(workflow)
			if pos, ok := layout.Positions[selected]; a.revealCheck && ok {
				revealRow(&a.graphTop, pos.Y, area)
			}
			a.graphTop = min(a.graphTop, max(0, layout.Height-area))
			a.paintWorkflow(c, x, graphY, width, area, a.graphTop, workflow, layout, selected)
			return scrollIndicator(a.graphTop, layout.Height, area)
		}
	}
	return a.drawCompactWorkflow(c, x+2, graphY, width-4, area, workflow)
}

func (a *app) drawCompactWorkflow(c *screen.Canvas, x, y, width, height int, workflow review.Workflow) string {
	names := map[string]string{}
	for _, job := range workflow.Jobs {
		names[job.ID] = job.Name
	}
	jobs := append([]review.Job(nil), workflow.Jobs...)
	if depth, ok := workflowgraph.Depths(jobs); ok {
		slices.SortStableFunc(jobs, func(a, b review.Job) int { return depth[a.ID] - depth[b.ID] })
	}
	type row struct {
		id       string
		name     string
		mark     string
		color    int
		owner    review.Job
		selected bool
		changed  bool
		running  bool
	}
	var rows []row
	for _, job := range jobs {
		a.local.add(len(rows), job.Name, job.ID)
		mark, color := jobMark(job)
		rows = append(rows, row{running: a.runningJob(job), changed: a.jobChanged(job), id: job.ID, name: job.Name, mark: mark, color: color})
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
	if a.local.query != "" {
		a.revealSearchJob(workflow, &a.graphTop, height, width)
	}
	selected := a.chosenCheckID(workflow)
	for i := range rows {
		rows[i].selected = selected != "" && rows[i].id == selected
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
		a.mouse.add(x, y, width, 1, mouseTarget{job: owner.ID})
		mark, color := jobMark(owner)
		if a.runningJob(owner) {
			mark = a.motion.spinner()
		}
		c.Fill(x, y, width, 1, style(ink, chrome, false))
		c.Text(x, y, 1, mark, style(color, chrome, true))
		if a.jobChanged(owner) {
			c.Text(x-1, y, 1, "✦", style(yellow, chrome, true))
		}
		c.Text(x+2, y, width-2, screen.TailText(owner.Name, width-2), style(ink, chrome, true))
		y++
		height--
	}
	for i, row := range rows[a.graphTop:min(len(rows), a.graphTop+height)] {
		if row.id != "" {
			a.mouse.add(x, y+i, width, 1, mouseTarget{job: row.id})
		}
		fg, bg := ink, base
		if row.selected {
			bg = selectionBG
			c.Fill(x, y+i, width, 1, style(ink, bg, false))
			c.Text(x+1, y+i, 1, "›", style(selectionMarker, bg, true))
		}
		if row.changed {
			c.Text(x-1, y+i, 1, "✦", style(yellow, bg, true))
		}
		if row.running {
			row.mark = a.motion.spinner()
		}
		c.Text(x, y+i, 1, row.mark, style(row.color, bg, true))
		if row.owner.ID != "" {
			fg = muted
		}
		c.Text(x+2, y+i, width-2, row.name, a.local.rowStyle(a.graphTop+i, style(fg, bg, row.selected)))
	}
	return scrollIndicator(a.graphTop, len(rows), height)
}

func (a *app) drawGraph(c *screen.Canvas, x, y, height, top int, jobs []review.Job, layout workflowgraph.Layout, stageLabel, selected string) {
	glyphs := [...]string{" ", "│", "│", "│", "─", "┘", "┐", "┤", "─", "└", "┌", "├", "─", "┴", "┬", "┼"}
	if top == 0 {
		for stage, col := range layout.Stages {
			label := fmt.Sprintf("%s %d", stageLabel, stage+1)
			c.Text(x+col, y, layout.Box, label, style(muted, base, true))
		}
	}
	for location, mask := range layout.Wires {
		if row := location.Y - top; row >= 0 && row < height {
			glyph, tone := glyphs[mask], wire
			if layout.Crossings[location] {
				glyph = "╪"
			}
			if layout.Arrows[location] {
				glyph, tone = "›", muted
			}
			c.Text(x+location.X, y+row, 1, glyph, style(tone, base, false))
		}
	}
	ruleLine := strings.Repeat("─", layout.Box-2)
	upper, lower := "╭"+ruleLine+"╮", "╰"+ruleLine+"╯"
	for _, job := range jobs {
		location := layout.Positions[job.ID]
		row, col := location.Y-top, x+location.X
		mark, color := jobMark(job)
		if row >= 0 && row < height && a.runningJob(job) {
			mark = a.motion.spinner()
		}
		focused := selected != "" && job.ID == selected
		nameStyle := func(bg int) screen.Style {
			if a.local.onJob(job.ID) {
				return style(ink, runSelectionBG, true)
			}
			return style(ink, bg, true)
		}
		if !layout.Framed {
			if row >= 0 && row < height {
				bg := chrome
				if focused {
					bg = selectionBG
				}
				c.Fill(col, y+row, layout.Box, 1, style(ink, bg, false))
				if focused {
					c.Text(col, y+row, 1, "▎", style(selectionMarker, bg, true))
				}
				c.Text(col+1, y+row, 1, mark, style(color, bg, true))
				if a.jobChanged(job) {
					c.Text(col+2, y+row, 1, "✦", style(yellow, bg, true))
				}
				c.Text(col+3, y+row, layout.Box-4, job.Name, nameStyle(bg))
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
			c.Text(col, y+row-1, layout.Box, upper, edgeStyle)
		}
		if row+1 >= 0 && row+1 < height {
			c.Text(col, y+row+1, layout.Box, lower, edgeStyle)
		}
		if row >= 0 && row < height {
			start, end := "│", "│"
			if layout.Wires[location]&workflowgraph.Left != 0 {
				start = "┤"
			}
			if layout.Wires[workflowgraph.Point{X: location.X + layout.Box - 1, Y: location.Y}]&workflowgraph.Right != 0 {
				end = "├"
			}
			c.Fill(col+1, y+row, layout.Box-2, 1, style(ink, bg, false))
			c.Text(col, y+row, 1, start, edgeStyle)
			c.Text(col+layout.Box-1, y+row, 1, end, edgeStyle)
			c.Text(col+1, y+row, 1, mark, style(color, bg, true))
			if a.jobChanged(job) {
				slot := col + 2
				if focused {
					slot = col + layout.Box - 2
				}
				c.Text(slot, y+row, 1, "✦", style(yellow, bg, true))
			}
			if focused {
				c.Text(col+2, y+row, 1, "›", style(selectionMarker, bg, true))
			}
			nameWidth := layout.Box - 4
			if focused && a.jobChanged(job) {
				nameWidth--
			}
			c.Text(col+3, y+row, nameWidth, screen.TailText(job.Name, nameWidth), nameStyle(bg))
		}
	}
}

// Share geometry and mouse targets between the full graph and the inline map.
func (a *app) paintWorkflow(c *screen.Canvas, x, graphY, width, area, top int, workflow review.Workflow, layout workflowgraph.Layout, selected string) {
	origin := x + 2 + (width-4-layout.Width)/2
	for id, pos := range layout.Positions {
		center := pos.Y - top
		radius := 0
		if layout.Framed {
			radius = 1
		}
		start, end := max(0, center-radius), min(area, center+radius+1)
		a.mouse.add(origin+pos.X, graphY+start, layout.Box, end-start, mouseTarget{job: id})
	}
	a.drawGraph(c, origin, graphY, area, top, workflow.Jobs, layout, a.tr("ステージ", "Stage"), selected)
}

// Only show a complete dependency map in space left over after the result list.
// The preview never changes the user's scroll position in the full graph.
func (a *app) inlineWorkflow(c *screen.Canvas, x, y, w, h int, workflow review.Workflow) {
	if !workflow.HasGraph || w < 60 || h < 3 || !slices.ContainsFunc(workflow.Jobs, func(j review.Job) bool { return len(j.Needs) > 0 }) {
		return
	}
	area := h - 1
	layout, ok := workflowgraph.Build(workflow.Jobs, w-4, area)
	if ok && layout.Framed && layout.Height > area {
		layout, ok = workflowgraph.Build(workflow.Jobs, w-4, 10)
	}
	if !ok || layout.Height > area {
		return
	}
	if area > layout.Height {
		y++
	}
	horizontal(c, x+2, y, w-4, rule, base)
	label := a.tr(" 依存図  ·  gw 拡大 ", " Dependencies  ·  gw Expand ")
	c.Text(x+4, y, w-8, label, style(link, base, true))
	a.mouse.add(x+4, y, screen.TextWidth(label), 1, mouseTarget{key: toggleGraph})
	a.paintWorkflow(c, x, y+1, w, layout.Height, 0, workflow, layout, a.chosenCheckID(workflow))
}
