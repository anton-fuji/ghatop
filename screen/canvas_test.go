package screen

import "testing"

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
