// Package workflowgraph plans terminal-cell positions and connections for workflow jobs.
package workflowgraph

import (
	"slices"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Depths returns the dependency stage of each job. Missing dependencies and cycles are invalid.
func Depths(jobs []review.Job) (map[string]int, bool) {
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

// Point locates a cell relative to the top-left of the graph.
type Point struct{ X, Y int }

// Layout contains the job positions and routed lines for a terminal viewport.
type Layout struct {
	Positions          map[string]Point
	Wires              wireCells
	Arrows, Crossings  map[Point]bool
	Stages             []int
	Width, Height, Box int
	Framed             bool
}

type wireCells map[Point]uint8

type wirePart struct {
	source, target string
	direction      uint8
}

// Build lays out a workflow. It returns false when a compact list is needed instead.
func Build(jobs []review.Job, width, viewport int) (Layout, bool) {
	depth, ok := Depths(jobs)
	if !ok || len(jobs) == 0 {
		return Layout{}, false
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
					return Layout{}, false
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
		return Layout{}, false
	}
	framed := box >= 17 && viewport >= 11
	if !framed && slices.ContainsFunc(jobs, func(job review.Job) bool {
		return screen.TextWidth(job.Name) > box-4
	}) {
		return Layout{}, false
	}
	pitch, nodeRows, stageRows := 2, 1, 0
	if framed {
		pitch, nodeRows, stageRows = 4, 3, 1
	}
	layout := Layout{
		Positions: make(map[string]Point, len(jobs)), Wires: wireCells{}, Arrows: map[Point]bool{},
		Crossings: map[Point]bool{}, Framed: framed,
		Width: len(columns)*box + padding, Height: stageRows + (maxJobs-1)*pitch + nodeRows, Box: box,
	}
	offset := 0
	for i, column := range columns {
		offset += gaps[i]
		if framed {
			layout.Stages = append(layout.Stages, offset)
		}
		for j, job := range column {
			row := stageRows + (nodeRows-1)/2 + (maxJobs-len(column))*pitch/2 + j*pitch
			layout.Positions[job.ID] = Point{offset, row}
		}
		offset += box
	}
	occupied := make(map[Point][]wirePart)
	for i, column := range columns {
		lane := 0
		for _, job := range column {
			target := layout.Positions[job.ID]
			for _, need := range job.Needs {
				source := layout.Positions[need]
				lane++
				track := source.X + box - 1 + lane
				if len(columns[i-1]) == 1 || len(column) == 1 {
					track = source.X + box + gaps[i]/2
				}
				start := Point{source.X + box - 1, source.Y}
				a := Point{track, source.Y}
				b := Point{track, target.Y}
				end := Point{target.X, target.Y}
				wire := wireCells{}
				wire.segment(start, a)
				wire.segment(a, b)
				wire.segment(b, end)
				if !layout.addWire(wire, need, job.ID, occupied) {
					return Layout{}, false
				}
				layout.Arrows[Point{target.X - 1, target.Y}] = true
			}
		}
	}
	return layout, true
}

func (layout Layout) addWire(wire wireCells, source, target string, occupied map[Point][]wirePart) bool {
	for location, direction := range wire {
		for _, part := range occupied[location] {
			if part.source == source || part.target == target {
				continue
			}
			// An unrelated wire may cross a straight section, but it must not
			// run on top of another wire or pass through a junction.
			if direction == up|down && part.direction == Left|Right ||
				direction == Left|Right && part.direction == up|down {
				layout.Crossings[location] = true
			} else {
				return false
			}
		}
		layout.Wires[location] |= direction
		occupied[location] = append(occupied[location], wirePart{source, target, direction})
	}
	return true
}

const (
	up uint8 = 1 << iota
	down
	// Left and Right denote horizontal connections in a wire cell.
	Left
	Right
)

func (wire wireCells) segment(from, to Point) {
	for from.X < to.X {
		wire[from] |= Right
		from.X++
		wire[from] |= Left
	}
	for from.Y < to.Y {
		wire[from] |= down
		from.Y++
		wire[from] |= up
	}
	for from.Y > to.Y {
		wire[from] |= up
		from.Y--
		wire[from] |= down
	}
}
