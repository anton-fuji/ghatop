// Package logview maps source lines to wrapped rows and tracks search and
// diagnostic positions independently of key bindings and terminal styling.
package logview

import (
	"slices"
	"strings"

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
	v.Top = max(0, min(v.Top, v.count-page))
	return v.visible(page)
}

func (v *Viewport) wrap(log review.JobLog, width int, diff bool) {
	if v.width == width {
		return
	}
	line := log.FailedLine
	if v.count == 0 {
		if !diff {
			v.indexErrors(log)
		}
		if v.ErrorIndex >= 0 && v.ErrorIndex < len(v.Errors) {
			line = v.Errors[v.ErrorIndex]
		}
	} else {
		line = v.LineAt(min(v.Top, v.count-1))
	}
	v.indexLines(log.Lines, width)
	v.Top = v.RowAt(max(0, line))
}

// Find moves to the row containing the first character of a matching line.
func (v *Viewport) Find(log review.JobLog, backward, includeCurrent bool) bool {
	if len(log.Lines) == 0 || v.count == 0 || v.Query == "" {
		return false
	}
	start := v.Match
	if start < 0 {
		start = v.LineAt(min(v.Top, v.count-1))
	}
	step := 1
	if backward {
		step = -1
	}
	first := 1
	if includeCurrent {
		first = 0
	}
	query := strings.ToLower(v.Query)
	for offset := first; offset < len(log.Lines)+first; offset++ {
		line := (start + step*offset + len(log.Lines)) % len(log.Lines)
		// Use the same tab expansion as WrapText. A match can span several rows.
		text := strings.ReplaceAll(log.Lines[line], "\t", "    ")
		offset := strings.Index(strings.ToLower(text), query)
		if offset < 0 {
			continue
		}
		v.ErrorIndex = -1
		v.Match = line
		v.Top = v.matchRow(line, offset)
		return true
	}
	return false
}

func (v *Viewport) JumpError(back bool, page int) bool {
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
		if !back && !found {
			i--
		}
	}
	if back {
		i--
	} else {
		i++
	}
	v.ErrorIndex = (i + len(v.Errors)) % len(v.Errors)
	v.Match = v.Errors[v.ErrorIndex]
	v.Top = max(0, v.RowAt(v.Match)-min(2, max(0, page-1)))
	return true
}
