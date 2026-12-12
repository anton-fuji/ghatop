package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestWrappedPRHeadingKeepsNumberWithTitle(t *testing.T) {
	pr := review.PR{Number: 128, Title: "注文一覧にステータスフィルターを追加"}
	a := app{detailFocus: true, height: 16}
	lines := a.prTitleRows(pr, 32)
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "#128  注文一覧") {
		t.Fatalf("PR number and title start should share a line: %q", lines)
	}
	for _, line := range lines {
		if screen.TextWidth(line) > 32 {
			t.Fatalf("heading did not respect the terminal width: %q", line)
		}
	}
}
