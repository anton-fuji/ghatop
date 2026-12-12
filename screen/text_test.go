package screen

import (
	"slices"
	"testing"
)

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
