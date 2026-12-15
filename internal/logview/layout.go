package logview

import (
	"sort"
	"strings"

	"github.com/anton-fuji/ghatop/internal/celltext"
)

// Printable ASCII needs only a row number. Other lines share a normalized
// string between search and rendering, even when the terminal is resized.
type lineLayout struct {
	start   int
	wrapped *wrappedLine
}

type wrappedLine struct {
	text   string
	starts []int
}

func (v *Viewport) indexLines(lines []string, width int) {
	if v.lines == nil {
		v.source = lines
		v.lines = make([]lineLayout, len(lines))
		for i, text := range lines {
			if !celltext.PrintableASCII(text) {
				normalized, fixed := celltext.Normalize(text)
				w := &wrappedLine{text: normalized}
				if !fixed {
					w.starts = make([]int, 0, len(normalized)/width+1)
				}
				v.lines[i].wrapped = w
			}
		}
	}
	v.width = width
	v.count = 0
	for i, entry := range v.lines {
		v.lines[i].start = v.count
		w := entry.wrapped
		if w == nil || w.starts == nil {
			v.count += max(1, (len(v.text(i))+width-1)/width)
			continue
		}
		w.starts = w.starts[:0]
		celltext.Wrap(w.text, width, func(start, _ int) { w.starts = append(w.starts, start) })
		v.count += len(w.starts)
	}
}

func (v *Viewport) text(line int) string {
	if w := v.lines[line].wrapped; w != nil {
		return w.text
	}
	return v.source[line]
}

func (v *Viewport) RowCount() int { return v.count }

// RowAt returns the first display row of a source line, or the end sentinel.
func (v *Viewport) RowAt(line int) int {
	if line >= len(v.lines) {
		return v.count
	}
	return v.lines[max(0, line)].start
}

func (v *Viewport) LineAt(row int) int {
	return sort.Search(len(v.lines), func(i int) bool { return v.lines[i].start > row }) - 1
}

func (v *Viewport) rowStart(line, part int) int {
	if w := v.lines[line].wrapped; w != nil && w.starts != nil {
		return w.starts[part]
	}
	return part * v.width
}

func (v *Viewport) matchRow(line, offset int) int {
	entry := v.lines[line]
	if w := entry.wrapped; w != nil && w.starts != nil {
		return entry.start + sort.Search(len(w.starts), func(i int) bool { return w.starts[i] > offset }) - 1
	}
	return entry.start + offset/v.width
}

func (v *Viewport) visible(page int) []Row {
	n := min(page, v.count-v.Top)
	if cap(v.page) < n {
		v.page = make([]Row, 0, n)
	} else {
		clear(v.page)
		v.page = v.page[:0]
	}
	if n <= 0 {
		return nil
	}
	line := v.LineAt(v.Top)
	for row := v.Top; row < v.Top+n; row++ {
		if row == v.RowAt(line+1) {
			line++
		}
		part := row - v.RowAt(line)
		text := v.text(line)
		start, end := v.rowStart(line, part), len(text)
		if row+1 < v.RowAt(line+1) {
			end = v.rowStart(line, part+1)
		}
		v.page = append(v.page, Row{Line: line, Text: strings.TrimSuffix(text[start:end], "\n"), First: part == 0})
	}
	return v.page
}
