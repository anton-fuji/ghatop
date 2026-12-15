package screen

import (
	"slices"
	"testing"
)

func TestTextClipsWithoutSplittingWideCharacters(t *testing.T) {
	c := New(5, 1, nil)
	c.Text(0, 0, 4, "日本語", Style{})
	if c.cells[0].text != "日" || !c.cells[1].tail || c.cells[2].text != "…" || c.cells[4].text != "" {
		t.Fatalf("unexpected cells: %+v", c.cells)
	}
	c.Text(1, 0, 1, "x", Style{})
	if c.cells[0].text != "" || c.cells[1].text != "x" || c.cells[1].tail {
		t.Fatalf("overwritten wide cluster left stale cells: %+v", c.cells)
	}
}

func TestDefaultCanvasMatchesExplicitWidth(t *testing.T) {
	for _, value := range []string{"", "x", "123456789", "a\u0301界", "a\tb", "\x00", "🍏"} {
		for limit := 1; limit <= 10; limit++ {
			got, want := New(8, 1, nil), New(8, 1, DefaultWidth)
			for _, c := range []*Canvas{got, want} {
				c.Text(0, 0, 8, "日本語", Style{})
				c.Text(1, 0, limit, value, Style{Bold: true})
			}
			if !slices.Equal(got.cells, want.cells) {
				t.Fatalf("value %q limit %d", value, limit)
			}
		}
	}
}
