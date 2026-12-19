// Package logview maps source lines to wrapped rows and tracks search and
// diagnostic positions independently of key bindings and terminal styling.
package logview

import (
	"slices"

	"github.com/anton-fuji/ghatop/review"
)

type Row struct {
	Line  int
	Text  string
	First bool
}

type Viewport struct {
	Top        int
	source     []string
	lines      []lineLayout
	count      int
	page       []Row
	Query      string
	Match      int
	hit        span
	pattern    literal
	Errors     []int
	ErrorIndex int
	width      int
}

// Reset discards positions when the job changes, preserving the search term.
func (v *Viewport) Reset() {
	*v = Viewport{Query: v.Query, Match: -1, ErrorIndex: -1}
}

func Diagnostic(line string) bool {
	return review.IsJobLogError(line) || review.JobLogLocation(line) != ""
}

func (v *Viewport) indexErrors(log review.JobLog) {
	v.Errors = nil
	v.ErrorIndex = -1
	for n, line := range log.Lines {
		if Diagnostic(line) {
			v.Errors = append(v.Errors, n)
		}
	}
	if len(v.Errors) > 0 {
		i, _ := slices.BinarySearch(v.Errors, log.FailedLine)
		if i < len(v.Errors) {
			v.ErrorIndex = i
		}
	}
}

// Layout keeps the initial failure in context and clamps the visible window
// after scrolling or resizing. Returned rows are valid until the next layout.
// Diff lines are not additional diagnostics.
func (v *Viewport) Layout(log review.JobLog, width, page int, diff bool) []Row {
	// A replaced log can have shorter lines even at the same terminal width.
	if len(v.source) != len(log.Lines) || len(v.source) > 0 && &v.source[0] != &log.Lines[0] {
		v.Reset()
	}
	page = max(1, page)
	initial := v.count == 0
	v.wrap(log, max(2, width), diff)
	if initial && diff {
		if v.count <= page {
			v.Top = 0
		} else {
			failure := v.RowAt(log.FailedLine)
			v.Top = max(0, v.Top-page/3)
			for v.Top > 0 && v.Top < v.count && v.Top != v.RowAt(v.LineAt(v.Top)) && failure-v.Top < page/2 {
				v.Top--
			}
		}
	} else if initial && v.ErrorIndex >= 0 {
		v.Top = max(0, v.Top-min(2, page-1))
	}
	// A height-only resize may move a previously clamped hit off screen.
	if v.Match >= 0 && v.hit.end > 0 {
		if row := v.matchRow(v.Match, v.hit.start); row < v.Top || row >= v.Top+page {
			v.Top = row
		}
	}
	v.Top = max(0, min(v.Top, v.count-page))
	return v.visible(page)
}

func (v *Viewport) wrap(log review.JobLog, width int, diff bool) {
	if v.width == width {
		return
	}
	line := log.FailedLine
	offset := 0
	if v.count == 0 {
		if !diff {
			v.indexErrors(log)
		}
		if v.ErrorIndex >= 0 && v.ErrorIndex < len(v.Errors) {
			line = v.Errors[v.ErrorIndex]
		}
	} else {
		row := min(v.Top, v.count-1)
		line = v.LineAt(row)
		offset = v.rowStart(line, row-v.RowAt(line))
		if v.Match >= 0 && v.hit.end > 0 {
			line, offset = v.Match, v.hit.start
		}
	}
	v.indexLines(log.Lines, width)
	v.Top = v.RowAt(max(0, line))
	if offset > 0 {
		v.Top = v.matchRow(line, offset)
	}
}

// JumpError moves by a signed count, wrapping at either end in one step.
func (v *Viewport) JumpError(delta, page int) bool {
	if len(v.Errors) == 0 || v.count == 0 {
		return false
	}
	i := v.ErrorIndex
	if i < 0 {
		line := v.LineAt(min(v.Top, v.count-1))
		if v.Match >= 0 {
			line = v.Match
		}
		pos, found := slices.BinarySearch(v.Errors, line)
		i = pos
		if delta > 0 && !found {
			i--
		}
	}
	n := len(v.Errors)
	v.ErrorIndex = (i + delta%n + n) % n
	v.hit = span{}
	v.Match = v.Errors[v.ErrorIndex]
	v.Top = max(0, v.RowAt(v.Match)-min(2, max(0, page-1)))
	return true
}

// MoveTo clears the active search or diagnostic when scrolling manually.
func (v *Viewport) MoveTo(row int) {
	v.Top = max(0, row)
	v.Match, v.ErrorIndex = -1, -1
	v.hit = span{}
}

func (v *Viewport) SetQuery(query string) {
	v.Query = query
	v.Match = -1
	v.hit = span{}
}
