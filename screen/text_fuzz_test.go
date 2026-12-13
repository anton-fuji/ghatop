package screen

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func FuzzTextLayout(f *testing.F) {
	for _, text := range []string{
		"", "日本語 abc", "👨‍👩‍👧‍👦🇯🇵e\u0301",
		"line\r\nnext\tend", "\x1b[2J\x00\x7f\xff", "\u200d\ufe0f",
	} {
		f.Add(text, uint8(7))
	}
	f.Fuzz(func(t *testing.T, text string, cells uint8) {
		if len(text) > 4096 {
			return
		}
		width := int(cells) + 2
		for _, lines := range [][]string{WrapText(text, width), WrapWords(text, width)} {
			for _, line := range lines {
				if !utf8.ValidString(line) || strings.IndexFunc(line, unicode.IsControl) >= 0 || TextWidth(line) > width {
					t.Fatalf("invalid row for width %d: %q", width, line)
				}
			}
		}
		if tail := TailText(text, width); TextWidth(tail) > width {
			t.Fatalf("tail exceeds %d cells: %q", width, tail)
		}
		c := New(width, 1, nil)
		c.Text(0, 0, width, text, Style{})
		c.Text(width-1, 0, 1, "!", Style{})
		for i, cell := range c.cells {
			if strings.IndexFunc(cell.text, unicode.IsControl) >= 0 || !utf8.ValidString(cell.text) {
				t.Fatalf("invalid cell %d: %q", i, cell.text)
			}
			if cell.tail != (i > 0 && DefaultWidth(c.cells[i-1].text) == 2) {
				t.Fatalf("broken wide cell at %d", i)
			}
		}
	})
}
