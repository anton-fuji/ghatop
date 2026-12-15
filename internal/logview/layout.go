package logview

import (
	"sort"
	"strings"

	"github.com/anton-fuji/ghatop/internal/celltext"
	"github.com/anton-fuji/ghatop/screen"
)

// Keep one entry per source line. Only variable-width lines need individual
// wrap boundaries. The log and this index have the same lifetime.
type lineLayout struct {
	start int
	parts []string
}

func (v *Viewport) indexLines(lines []string, width int) {
	v.source = lines
	v.width = width
	v.count = 0
	if cap(v.lines) < len(lines) {
		v.lines = make([]lineLayout, len(lines))
	} else {
		clear(v.lines)
		v.lines = v.lines[:len(lines)]
	}
	for i, text := range lines {
		entry := &v.lines[i]
		entry.start = v.count
		if celltext.PrintableASCII(text) {
			v.count += max(1, (len(text)+width-1)/width)
		} else {
			entry.parts = screen.WrapText(text, width)
			v.count += len(entry.parts)
		}
	}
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

func (v *Viewport) visible(page int) []Row {
	n := min(page, v.count-v.Top)
	if cap(v.page) < n {
		v.page = make([]Row, 0, n)
	} else {
		clear(v.page)
		v.page = v.page[:0]
	}
	if n == 0 {
		return nil
	}
	line := v.LineAt(v.Top)
	for row := v.Top; row < v.Top+n; row++ {
		if row == v.RowAt(line+1) {
			line++
		}
		entry := v.lines[line]
		part := row - entry.start
		var text string
		if entry.parts != nil {
			text = entry.parts[part]
		} else {
			source := v.source[line]
			start := part * v.width
			text = source[start:min(start+v.width, len(source))]
		}
		v.page = append(v.page, Row{Line: line, Text: text, First: part == 0})
	}
	return v.page
}

func (v *Viewport) matchRow(line, offset int) int {
	layout := v.lines[line]
	if layout.parts == nil {
		return layout.start + offset/v.width
	}
	for i, part := range layout.parts {
		size := len(strings.ToLower(part))
		if offset < size {
			return layout.start + i
		}
		offset -= size
	}
	return layout.start
}
