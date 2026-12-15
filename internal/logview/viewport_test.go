package logview

import (
	"github.com/anton-fuji/ghatop/review"
	"testing"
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
	if !v.Find(log, false, true) || v.Match != 2 || v.Rows[v.Top].Text != "    1234Ne" {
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
	if v.Query != "needle" || len(v.Rows) != 0 || v.JumpError(false, 2) || v.Find(log, false, true) {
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
