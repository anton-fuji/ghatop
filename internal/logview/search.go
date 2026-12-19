package logview

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/anton-fuji/ghatop/internal/celltext"
)

// Byte offsets in the displayed (tab-expanded) source line.
type span struct{ start, end int }

// Keep only the pattern and its prefix table. A KMP scan folds each rune as
// needed without allocating a lowercase copy of every line on each n/N.
type literal struct {
	query  string
	runes  []rune
	prefix []int
}

func compileLiteral(query string) literal {
	chars := []rune(strings.ToLower(query))
	prefix := make([]int, len(chars))
	for i, j := 1, 0; i < len(chars); i++ {
		for j > 0 && chars[i] != chars[j] {
			j = prefix[j-1]
		}
		if chars[i] == chars[j] {
			j++
		}
		prefix[i] = j
	}
	return literal{query, chars, prefix}
}

// Search for a match whose first byte is in [lo,hi). Its end can fall
// outside the interval so overlapping matches work in either direction.
func (p *literal) find(text string, lo, hi int, back bool) (span, bool) {
	if lo >= hi {
		return span{}, false
	}
	n := len(p.runes)
	limit := hi + (n-1)*utf8.UTFMax
	end, j := 0, 0
	for i, r := range text[lo:] {
		if lo+i >= limit {
			break
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		} else if r >= utf8.RuneSelf {
			r = unicode.ToLower(r)
		}
		for j > 0 && p.runes[j] != r {
			j = p.prefix[j-1]
		}
		if p.runes[j] != r {
			continue
		}
		j++
		if j == n {
			// Case conversion can change the byte length (e.g. K -> k).
			_, size := utf8.DecodeRuneInString(text[lo+i:])
			last := lo + i + size
			if last > hi && rewind(text, last, n) >= hi {
				break
			}
			end = last
			if !back {
				break
			}
			j = p.prefix[j-1]
		}
	}
	if end == 0 {
		return span{}, false
	}
	return span{rewind(text, end, n), end}, true
}

func rewind(text string, end, count int) int {
	for range count {
		_, size := utf8.DecodeLastRuneInString(text[:end])
		end -= size
	}
	return end
}

// Find visits the remainder of the current line, other lines, then the
// skipped part of the starting line. A single hit wraps to itself.
func (v *Viewport) Find(backward, includeCurrent bool) bool {
	if v.count == 0 || v.Query == "" {
		return false
	}
	if v.pattern.query != v.Query {
		v.pattern = compileLiteral(v.Query)
	}
	row := min(v.Top, v.count-1)
	start := v.LineAt(row)
	pivot := v.rowStart(start, row-v.RowAt(start))
	if v.Match >= 0 {
		start, pivot = v.Match, v.hit.start
		if !includeCurrent && !backward {
			_, size := utf8.DecodeRuneInString(v.text(start)[pivot:])
			pivot += size
		}
	}
	count := len(v.lines)
	for i := 0; i <= count; i++ {
		line := (start + i) % count
		if backward {
			line = (start + count - i) % count
		}
		text := v.text(line)
		lo, hi := 0, len(text)
		if i == 0 && !backward || i == count && backward {
			lo = pivot
		}
		if i == 0 && backward || i == count && !backward {
			hi = pivot
		}
		if found, ok := v.pattern.find(text, lo, hi, backward); ok {
			v.ErrorIndex = -1
			v.Match, v.hit = line, found
			v.Top = v.matchRow(line, found.start)
			return true
		}
	}
	return false
}

// Highlight returns the cell column and complete clusters covered by the
// current occurrence on one display row, including continuation rows.
func (v *Viewport) Highlight(row int, part Row) (int, string) {
	if part.Line != v.Match || v.hit.end == 0 {
		return 0, ""
	}
	offset := v.rowStart(part.Line, row-v.RowAt(part.Line))
	lo, hi := v.hit.start-offset, v.hit.end-offset
	if hi <= 0 || lo >= len(part.Text) {
		return 0, ""
	}
	column, start, end := 0, 0, 0
	for end < len(part.Text) && end < hi {
		next := end + celltext.Next(part.Text[end:])
		if next <= lo {
			column += celltext.Width(part.Text[end:next])
			start = next
		}
		end = next
	}
	return column, part.Text[start:end]
}
