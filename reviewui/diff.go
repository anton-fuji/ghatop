package reviewui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/anton-fuji/ghatop/screen"
)

var hunkStart = regexp.MustCompile(`^@@ -([0-9]+)(?:,[0-9]+)? \+([0-9]+)(?:,[0-9]+)? @@`)

type diffLine struct {
	text     string
	kind     byte
	old, new int
}

func parsePatch(patch string) ([]diffLine, int) {
	var lines []diffLine
	old, next, digits := 0, 0, 1
	foundHunk := false
	for _, text := range strings.Split(strings.TrimSuffix(patch, "\n"), "\n") {
		line := diffLine{text: text}
		if match := hunkStart.FindStringSubmatch(text); match != nil {
			var oldErr, newErr error
			old, oldErr = strconv.Atoi(match[1])
			next, newErr = strconv.Atoi(match[2])
			foundHunk = oldErr == nil && newErr == nil
			line.kind = '@'
		} else if foundHunk && len(text) > 0 {
			switch text[0] {
			case '-':
				line.kind, line.old, line.text = '-', old, text[1:]
				old++
			case '+':
				line.kind, line.new, line.text = '+', next, text[1:]
				next++
			case ' ':
				line.kind, line.old, line.new, line.text = ' ', old, next, text[1:]
				old++
				next++
			}
		}
		digits = max(digits, len(strconv.Itoa(max(line.old, line.new))))
		lines = append(lines, line)
	}
	return lines, digits
}

type patchRow struct {
	text, numbers, mark string
	fg, bg, markerFG    int
}

func patchRows(patch string, width int) ([]patchRow, int) {
	return (&detailSearch{}).patchRows(patch, width)
}

func (s *detailSearch) patchRows(patch string, width int) ([]patchRow, int) {
	lines, digits := parsePatch(patch)
	both := width >= 2*digits+9
	gutter := min(digits+1, max(0, width-4))
	if both {
		gutter = 2*digits + 2
	}
	label := func(number int) string {
		if number == 0 {
			return ""
		}
		return strconv.Itoa(number)
	}
	var rows []patchRow
	for _, line := range lines {
		fg, bg, markerFG := diffContextFG, base, diffContextFG
		mark, numbers := "", ""
		switch line.kind {
		case '@':
			fg, bg = diffHunkFG, diffHunkBG
		case '+':
			fg, bg, markerFG, mark = diffAddedText, diffAddedBG, additionFG, "+"
		case '-':
			fg, bg, markerFG, mark = diffRemovedText, diffRemovedBG, deletionFG, "−"
		}
		if line.old != 0 || line.new != 0 {
			if both {
				numbers = fmt.Sprintf("%*s %*s", digits, label(line.old), digits, label(line.new))
			} else {
				number := line.new
				if line.kind == '-' {
					number = line.old
				}
				numbers = fmt.Sprintf("%*s", min(digits, gutter-1), label(number))
			}
		}
		if line.kind == '@' {
			parts := screen.WrapWords(line.text, width-2)
			s.wrapped(len(rows), line.text, parts)
			for i, text := range parts {
				if i > 0 {
					text = "↳ " + text
				}
				rows = append(rows, patchRow{text: text, fg: fg, bg: bg, markerFG: fg})
			}
			continue
		}
		if line.kind == 0 {
			parts := screen.WrapText(line.text, width)
			s.wrapped(len(rows), line.text, parts)
			for _, text := range parts {
				rows = append(rows, patchRow{text: text, fg: fg, bg: bg, markerFG: fg})
			}
			continue
		}
		parts := screen.WrapText(line.text, width-gutter-2)
		s.wrapped(len(rows), line.text, parts)
		for i, text := range parts {
			if i > 0 {
				mark, numbers = "↳", ""
			}
			rows = append(rows, patchRow{text: text, numbers: numbers, mark: mark, fg: fg, bg: bg, markerFG: markerFG})
		}
	}
	return rows, gutter
}

func (a *app) drawPatch(c *screen.Canvas, x, y, w, h int, patch string) {
	rows, gutter := a.local.patchRows(patch, w)
	a.local.reveal(&a.fileTop, h, w)
	a.fileTop = min(a.fileTop, max(0, len(rows)-h))
	for i, row := range rows[a.fileTop:min(len(rows), a.fileTop+h)] {
		if a.local.onRow(a.fileTop + i) {
			row.bg = runSelectionBG
			c.Text(x-1, y+i, 1, "›", style(selectionMarker, base, true))
		}
		c.Fill(x, y+i, w, 1, style(row.markerFG, row.bg, false))
		if row.numbers != "" || row.mark != "" {
			c.Text(x, y+i, gutter, row.numbers, style(diffLineNumber, row.bg, false))
			c.Text(x+gutter-1, y+i, 1, "│", style(diffSeparator, row.bg, false))
			c.Text(x+gutter, y+i, 1, row.mark, style(row.markerFG, row.bg, true))
			c.Text(x+gutter+2, y+i, w-gutter-2, row.text, style(row.fg, row.bg, false))
		} else {
			c.Text(x, y+i, w, row.text, style(row.fg, row.bg, false))
		}
	}
}
