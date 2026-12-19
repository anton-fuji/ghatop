package screen

import (
	"strings"
	"unicode"

	"github.com/anton-fuji/ghatop/internal/celltext"
)

func splitInto(clusters []string, value string) []string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)

	for len(value) > 0 {
		n := celltext.Next(value)
		clusters = append(clusters, value[:n])
		value = value[n:]
	}
	return clusters
}

// DefaultWidth handles common Japanese characters, combining marks and emoji.
// Use a custom width policy for terminals with different conventions.
func DefaultWidth(cluster string) int {
	return celltext.Width(cluster)
}

// TextWidth returns the width of a line using the default terminal width policy.
func TextWidth(line string) int {
	if celltext.PrintableASCII(line) {
		return len(line)
	}
	var scratch [64]string
	width := 0
	for _, cluster := range splitInto(scratch[:0], line) {
		width += DefaultWidth(cluster)
	}
	return width
}

// WrapText wraps text at display-cell boundaries, preserving line breaks.
func WrapText(text string, width int) []string {
	if width < 2 {
		return nil
	}
	var lines []string
	if celltext.PrintableASCII(text) {
		for len(text) > width {
			lines = append(lines, strings.Clone(text[:width]))
			text = text[width:]
		}
		return append(lines, strings.Clone(text))
	}
	text, _ = celltext.Normalize(text)
	celltext.Wrap(text, width, func(start, end int) {
		lines = append(lines, strings.Clone(text[start:end]))
	})
	return lines
}

// WrapWords preserves line breaks and prefers wrapping at spaces. Long words
// and runs without spaces still wrap at display-cluster boundaries.
func WrapWords(text string, width int) []string {
	if width < 2 {
		return nil
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\t", "    ")
	var rows []string
	for _, line := range strings.Split(text, "\n") {
		var scratch [64]string
		clusters := splitInto(scratch[:0], line)
		if len(clusters) == 0 {
			rows = append(rows, "")
			continue
		}
		for start := 0; start < len(clusters); {
			end, cells, lastSpace := start, 0, -1
			hasText := false
			for end < len(clusters) {
				cluster := clusters[end]
				size := DefaultWidth(cluster)
				space := strings.TrimSpace(cluster) == ""
				if hasText && space {
					lastSpace = end
				}
				if cells+size > width {
					break
				}
				hasText = hasText || !space
				cells += size
				end++
			}
			if end < len(clusters) && lastSpace > start {
				rows = append(rows, strings.TrimRightFunc(strings.Join(clusters[start:lastSpace], ""), unicode.IsSpace))
				start = lastSpace + 1
				for start < len(clusters) && strings.TrimSpace(clusters[start]) == "" {
					start++
				}
			} else {
				rows = append(rows, strings.Join(clusters[start:end], ""))
				start = end
			}
		}
	}
	return rows
}

// TailText shortens a line at its beginning, keeping the rightmost display cells.
func TailText(value string, width int) string {
	if width < 1 {
		return ""
	}
	if TextWidth(value) <= width {
		return value
	}
	var scratch [64]string
	clusters := splitInto(scratch[:0], value)
	start, cells := len(clusters), 1
	for start > 0 {
		size := DefaultWidth(clusters[start-1])
		if cells+size > width {
			break
		}
		cells += size
		start--
	}
	return "…" + strings.Join(clusters[start:], "")
}
