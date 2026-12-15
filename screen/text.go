package screen

import (
	"strings"
	"unicode"
)

func combining(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || r >= 0x1f3fb && r <= 0x1f3ff
}

func flag(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

func splitInto(clusters []string, value string) []string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)

	start, prev := 0, rune(0)
	regional := 0
	for i, r := range value {
		if i > 0 && !combining(r) && r != '\u200d' && prev != '\u200d' && !(flag(r) && regional%2 == 1) {
			clusters = append(clusters, value[start:i])
			start = i
		}
		if flag(r) {
			regional++
		} else {
			regional = 0
		}
		prev = r
	}
	if len(value) > 0 {
		clusters = append(clusters, value[start:])
	}
	return clusters
}

// DefaultWidth handles common Japanese characters, combining marks and emoji.
// Use a custom width policy for terminals with different conventions.
func DefaultWidth(cluster string) int {
	width := 0
	for _, r := range cluster {
		switch {
		case r == '\ufe0f' || r == '\u20e3':
			width = 2
		case combining(r), r == '\u200d', unicode.Is(unicode.Cf, r):
		case r >= 0x1100 && r <= 0x115f,
			r >= 0x2e80 && r <= 0xa4cf && r != 0x303f,
			r >= 0xac00 && r <= 0xd7a3,
			r >= 0xf900 && r <= 0xfaff,
			r >= 0xfe10 && r <= 0xfe6f,
			r >= 0xff01 && r <= 0xff60,
			r >= 0xffe0 && r <= 0xffe6,
			r >= 0x1f000 && r <= 0x1faff,
			r >= 0x20000 && r <= 0x3fffd:
			width = 2
		default:
			width = max(width, 1)
		}
	}
	return width
}

// TextWidth returns the width of a line using the default terminal width policy.
func TextWidth(line string) int {
	if printableASCII(line) {
		return len(line)
	}
	var scratch [64]string
	width := 0
	for _, cluster := range splitInto(scratch[:0], line) {
		width += DefaultWidth(cluster)
	}
	return width
}

// Printable ASCII logs need no per-character cluster or width calculations.
// Check the whole line first since a combining mark may follow an ASCII base.
func printableASCII(line string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] < ' ' || line[i] > '~' {
			return false
		}
	}
	return true
}

// WrapText wraps text at display-cell boundaries, preserving line breaks.
func WrapText(text string, width int) []string {
	if width < 2 {
		return nil
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\t", "    ")
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if printableASCII(line) {
			// Keep rows independent so one short row cannot pin a large log.
			for len(line) > width {
				lines = append(lines, strings.Clone(line[:width]))
				line = line[width:]
			}
			lines = append(lines, strings.Clone(line))
			continue
		}
		var scratch [64]string
		var current strings.Builder
		cells := 0
		for _, cluster := range splitInto(scratch[:0], line) {
			size := DefaultWidth(cluster)
			if cells+size > width {
				lines = append(lines, current.String())
				current.Reset()
				cells = 0
			}
			current.WriteString(cluster)
			cells += size
		}
		lines = append(lines, current.String())
	}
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
