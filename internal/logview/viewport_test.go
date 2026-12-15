package logview

import (
	"slices"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestSearchAndErrorNavigation(t *testing.T) {
	log := review.JobLog{Lines: []string{"start", "x.go:12: error", "\t1234Needle", "##[error]needle", "end"}, FailedLine: 1}
	var v Viewport
	v.Reset()
	v.Layout(log, 10, 3, false)
	if v.ErrorIndex != 0 || len(v.Errors) != 2 {
		t.Fatalf("diagnostics: %v", v.Errors)
	}
	v.Query = "needle"
	if !v.Find(log, false, true) || v.Match != 2 || v.Layout(log, 10, 1, false)[0].Text != "    1234Ne" {
		t.Fatal("cross-row search")
	}
	if !v.Find(log, true, false) || v.Match != 3 {
		t.Fatal("reverse search did not wrap")
	}
	if !v.JumpError(false, 3) || v.Match != 1 {
		t.Fatal("next error did not wrap")
	}
	if !v.JumpError(true, 3) || v.Match != 3 {
		t.Fatal("previous error did not wrap")
	}
	v.Reset()
	if v.Query != "needle" || v.RowCount() != 0 || v.JumpError(false, 2) || v.Find(log, false, true) {
		t.Fatal("reset retained stale positions")
	}
}

func TestDiffAndResize(t *testing.T) {
	var v Viewport
	v.Reset()
	log := review.JobLog{Lines: []string{"first", "unchanged", "##[error]new", "tail"}, FailedLine: 2}
	rows := v.Layout(log, 8, 2, true)
	if len(rows) != 2 || rows[0].Line != 2 || v.JumpError(false, 2) {
		t.Fatal(rows)
	}
	v.Top = 100
	rows = v.Layout(log, 40, 2, true)
	if len(rows) != 2 || rows[1].Text != "tail" {
		t.Fatal(rows)
	}
	if rows = v.Layout(log, 40, 10, true); len(rows) != 4 || v.Top != 0 {
		t.Fatal(rows)
	}
}

func TestLayoutMatchesWrappedRows(t *testing.T) {
	log := review.JobLog{Lines: []string{"", "abcde12345", strings.Repeat("x", 4096), "日本語\tfoo", "e\u0301😃test", "a\nb", "", "end"}}
	var v Viewport
	for _, w := range []int{2, 9, 29, 110, 4096} {
		var want []Row
		v.Layout(log, w, 7, false)
		for i, text := range log.Lines {
			if v.RowAt(i) != len(want) {
				t.Fatalf("width %d line %d start", w, i)
			}
			for j, s := range screen.WrapText(text, w) {
				want = append(want, Row{Line: i, Text: s, First: j == 0})
			}
		}
		if v.RowCount() != len(want) {
			t.Fatalf("width %d got %d rows, want %d", w, v.RowCount(), len(want))
		}
		for top := 0; top < len(want); top++ {
			v.Top = top
			got := v.Layout(log, w, 7, false)
			start := min(top, len(want)-7)
			if v.LineAt(top) != want[top].Line || !slices.Equal(got, want[start:start+7]) {
				t.Fatalf("width %d top %d", w, top)
			}
		}
	}
}

func TestASCIISearchAndReplacement(t *testing.T) {
	log := review.JobLog{Lines: []string{"abcdefghNEEDLE", "1234567needle"}}
	v := Viewport{Query: "needle"}
	v.Layout(log, 4, 1, false)
	if !v.Find(log, false, true) || v.Top != 2 || !v.Find(log, false, false) || v.Top != 5 || !v.Find(log, true, false) || v.Top != 2 {
		t.Fatalf("search at row %d", v.Top)
	}
	log.Lines = []string{"x", "y"}
	rows := v.Layout(log, 4, 1, false)
	if v.RowCount() != 2 || rows[0].Text != "x" || v.Match != -1 {
		t.Fatal("stale layout after replacing log")
	}
}
