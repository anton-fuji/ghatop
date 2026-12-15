package screen

import (
	"slices"
	"testing"
)

func TestWrapTextLogLines(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width int
		want  []string
	}{
		{"", 2, []string{""}},
		{"ab", 1, nil},
		{"abc123\r\n\n~ !\n", 3, []string{"abc", "123", "", "~ !", ""}},
		{"ab\tc", 4, []string{"ab  ", "  c"}},
		{"ab\x1bcd\x7f", 3, []string{"ab ", "cd "}},
		{"abe\u0301fg\nabc日d", 3, []string{"abe\u0301", "fg", "abc", "日d"}},
		{"ab👩‍💻c", 3, []string{"ab", "👩‍💻c"}},
	} {
		if got := WrapText(tc.text, tc.width); !slices.Equal(got, tc.want) {
			t.Errorf("WrapText(%q, %d) = %q, want %q", tc.text, tc.width, got, tc.want)
		}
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
