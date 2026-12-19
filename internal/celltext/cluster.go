package celltext

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func combining(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || r >= 0x1f3fb && r <= 0x1f3ff
}

func flag(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

// Next returns the byte length of the first display cluster in nonempty text.
// An ASCII base can still be followed by a combining mark or a joiner.
func Next(text string) int {
	if text[0] < utf8.RuneSelf && (len(text) == 1 || text[1] < utf8.RuneSelf) {
		return 1
	}
	prev, n := utf8.DecodeRuneInString(text)
	odd := flag(prev)
	for n < len(text) {
		r, size := utf8.DecodeRuneInString(text[n:])
		if !combining(r) && r != '\u200d' && prev != '\u200d' && !(flag(r) && odd) {
			break
		}
		odd = flag(r) && !odd
		prev = r
		n += size
	}
	return n
}

// Width measures one display cluster in terminal cells.
func Width(cluster string) int {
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

// Normalize expands tabs once, keeping byte offsets shared by wrapping and search.
func Normalize(text string) (normalized string, fixedWidth bool) {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\t", "    ")
	if PrintableASCII(text) {
		return text, true
	}
	return strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text), false
}

// Wrap reports byte ranges in normalized text, excluding explicit newlines.
// The caller decides whether to retain offsets or independent copies.
func Wrap(text string, width int, emit func(start, end int)) {
	if width < 2 {
		return
	}
	base := 0
	for line := range strings.SplitSeq(text, "\n") {
		start, cells := 0, 0
		for i := 0; i < len(line); {
			n, size := 1, 1
			if line[i] >= utf8.RuneSelf || i+1 < len(line) && line[i+1] >= utf8.RuneSelf {
				n = Next(line[i:])
				size = Width(line[i : i+n])
			}
			if cells+size > width {
				emit(base+start, base+i)
				start, cells = i, 0
			}
			i += n
			cells += size
		}
		emit(base+start, base+len(line))
		base += len(line) + 1
	}
}
