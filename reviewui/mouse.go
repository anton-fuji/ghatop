package reviewui

import (
	"image"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Targets are registered as cells are drawn, in paint order. The last target
// under a click wins, so a popup can never activate a background control.
type mouseTarget struct {
	area    image.Rectangle
	key     rune
	pr      int
	job     string
	failure string
	run     int // one-based Actions row
	command int // one-based palette row
}

type mouseState struct {
	footer    map[string]rune
	targets   []mouseTarget
	popup     image.Rectangle
	divider   int
	preferred int
	dragging  bool
	grab      int
	last      mouseTarget
	at        time.Time
	point     image.Point
}

func (m *mouseState) beginFrame() {
	m.targets = m.targets[:0]
	m.popup = image.Rectangle{}
	m.divider = 0
}

func (m *mouseState) add(x, y, w, h int, t mouseTarget) {
	if w <= 0 || h <= 0 {
		return
	}
	t.area = image.Rect(x, y, x+w, y+h)
	m.targets = append(m.targets, t)
}

func (m *mouseState) split(width, defaultX int) int {
	m.divider = defaultX
	if m.preferred > 0 {
		m.divider = max(32, min(width-39, m.preferred))
	}
	return m.divider
}

func (m *mouseState) cancel() {
	m.dragging = false
	m.at = time.Time{}
}

func (m *mouseState) double(t mouseTarget, p image.Point, now time.Time) bool {
	if !m.at.IsZero() && now.Sub(m.at) <= 400*time.Millisecond && m.last == t && p.In(image.Rect(m.point.X-1, m.point.Y-1, m.point.X+2, m.point.Y+2)) {
		m.at = time.Time{}
		return true
	}
	m.last, m.point, m.at = t, p, now
	return false
}

// Return a key for actions that already have a keyboard handler. Zero means
// the event was handled here or has no action.
func (a *app) mouseKey(e term.Mouse, now time.Time) rune {
	m := &a.mouse
	p := image.Pt(e.X, e.Y)
	if e.Kind == term.MouseRelease {
		m.dragging = false
		a.replay.scrubbing = false
		return 0
	}
	if !p.In(image.Rect(0, 0, a.width, a.height)) || a.width < 22 || a.height < 9 {
		m.cancel()
		return 0
	}
	if a.inReplay() && !a.replay.track.Empty() && (e.Kind == term.MousePress && p.In(a.replay.track) || e.Kind == term.MouseDrag && a.replay.scrubbing) {
		m.cancel()
		a.replay.scrubbing = true
		a.scrubReplay(e.X)
		return 0
	}
	if e.Kind == term.MouseDrag {
		if m.dragging && m.divider > 0 && m.popup.Empty() {
			m.preferred = max(32, min(a.width-39, e.X+m.grab))
		} else if p != m.point {
			m.cancel()
		}
		return 0
	}
	m.dragging = false
	a.prefix = 0
	if a.prompt != noPrompt && a.prompt != commandPrompt {
		m.cancel()
		return 0
	}
	if !m.popup.Empty() && !p.In(m.popup) {
		m.cancel()
		if e.Kind == term.MousePress {
			if a.helpOpen {
				a.helpSearch = helpSearchState{}
			}
			return 27
		}
		return 0
	}
	if e.Kind == term.WheelDown || e.Kind == term.WheelUp {
		m.cancel()
		key := term.Down
		if e.Kind == term.WheelUp {
			key = term.Up
		}
		if !m.popup.Empty() || a.titleOpen || a.jobLog != nil || a.detailFocus {
			return key
		}
		if m.divider != 0 && e.X >= m.divider {
			a.scrollDetail(scrollOffset(key, 1))
		} else {
			a.move(key)
		}
		return 0
	}
	if e.Kind != term.MousePress {
		return 0
	}
	if a.panel.kind != 0 || a.runs.op.stage != opClosed {
		return 0
	}
	if m.popup.Empty() && m.divider != 0 && e.X >= m.divider-2 && e.X <= m.divider && e.Y >= bodyTop-2 && e.Y < a.height-2 {
		m.cancel()
		m.dragging, m.grab = true, m.divider-e.X
		return 0
	}
	for i := len(m.targets) - 1; i >= 0; i-- {
		t := m.targets[i]
		if !p.In(t.area) {
			continue
		}
		if a.prompt == commandPrompt || a.helpOpen || a.quota.open || a.runs.open {
			if a.runs.open && a.prompt == noPrompt && !a.quota.open && !a.helpOpen && !a.runs.Editing {
				if t.key == ':' || t.key == '?' || t.key == '\t' {
					return t.key
				}
				if t.run > 0 {
					a.runs.Select(t.run - 1)
				}
			}
			if t.command > 0 && a.prompt == commandPrompt {
				a.commandIndex = t.command - 1
			}
			m.cancel()
			return 0
		}
		if t.pr != 0 {
			a.prReplaced = false
			if a.selected != t.pr {
				a.selected, a.detailTop = t.pr, 0
				a.resetPagePositions()
			}
			if m.double(t, p, now) {
				return 'l'
			}
			return 0
		}
		if t.failure != "" {
			if m.double(t, p, now) {
				a.openOverviewLog(t.failure)
			}
			return 0
		}
		if t.job != "" {
			workflow, _, _, _, _ := a.displayWorkflow()
			jobs := a.checkJobs(workflow)
			selected, member := a.chosenCheckJob(jobs)
			for index, job := range jobs {
				if job.id != t.job {
					continue
				}
				if index != selected {
					member = 0
				}
				a.local = detailSearch{}
				a.checkChoice = job.failures[member].Key()
				a.status = message{}
				t.failure = a.checkChoice
				if m.double(t, p, now) {
					a.openJobLog()
				}
				return 0
			}
			m.cancel()
			return 0
		}
		m.cancel()
		return t.key
	}
	m.cancel()
	return 0
}

// A job in Overview may belong to any run. Open the exact occurrence without
// changing the workflow, tab or matrix selection in Checks.
func (a *app) openOverviewLog(key string) {
	pr, ok := a.selectedPR()
	if !ok || a.runReplaced || (a.View.Source != "github" && a.View.Source != "demo") {
		return
	}
	for _, f := range review.CIFailures([]review.PR{pr}) {
		if f.Key() != key || a.View.Source == "github" && (f.Check.JobID <= 0 || f.Check.RunID <= 0) {
			continue
		}
		a.prReplaced = false
		a.jobLog = newJobLogView([]review.CIFailure{f}, 0)
		a.status = message{}
		return
	}
}

func (m *mouseState) footerTargets(x, y, width int, segment string) {
	footer := m.footer
	if footer == nil {
		footer = keymap.footer
	}
	for _, word := range strings.Split(segment, " ") {
		size := screen.TextWidth(word)
		if size > width {
			break
		}
		if word == commandName(showRuns) {
			m.add(x, y, size, 1, mouseTarget{key: showRuns})
		} else if word == "{}" {
			for i, brace := range word {
				m.add(x+i, y, 1, 1, mouseTarget{key: keymap.footer[string(brace)]})
			}
		} else if key, ok := footer[word]; ok {
			m.add(x, y, size, 1, mouseTarget{key: key})
		}
		x += size + 1
		width -= size + 1
	}
}
