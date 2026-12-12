package screen

import (
	"bytes"
	"slices"
	"strings"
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

func TestRendererWritesOnlyChangedRows(t *testing.T) {
	var out bytes.Buffer
	renderer := NewRenderer(&out)
	c := New(8, 2, nil)
	if err := renderer.Draw(c); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	c.Text(0, 1, 8, "日本語", Style{FG: 211})
	if err := renderer.Draw(c); err != nil {
		t.Fatal(err)
	}
	draw := out.String()
	if !strings.HasPrefix(draw, "\x1b[2;1H") || strings.Contains(draw, "\x1b[1;1H") || !strings.Contains(draw, "日本語") {
		t.Fatalf("unexpected diff output: %q", draw)
	}
	out.Reset()
	if err := renderer.Draw(c); err != nil || out.Len() != 0 {
		t.Fatalf("identical frame produced output: %q, %v", out.String(), err)
	}
}

func TestWordWrapAndTailUseDisplayWidth(t *testing.T) {
	wrapped := WrapWords("I changed\n長い日本語", 6)
	if !slices.Equal(wrapped, []string{"I", "change", "d", "長い日", "本語"}) {
		t.Fatalf("unexpected wrapping: %q", wrapped)
	}
	if wrapped := WrapWords("I changed", 7); !slices.Equal(wrapped, []string{"I", "changed"}) {
		t.Fatalf("word was split despite fitting on a line: %q", wrapped)
	}
	if got := TailText("長いフォルダ/ファイル.go", 12); got != "…ファイル.go" {
		t.Fatalf("unexpected tail: %q", got)
	}
}
