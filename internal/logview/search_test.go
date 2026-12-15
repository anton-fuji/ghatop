package logview

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestOccurrenceNavigation(t *testing.T) {
	var v Viewport
	log := review.JobLog{Lines: []string{"abaBA", "xABA", "none"}}
	v.Layout(log, 10, 3, false)
	v.SetQuery("aba")
	for i, tc := range []struct {
		back      bool
		line, col int
	}{
		{false, 0, 0}, {false, 0, 2}, {false, 1, 1}, {false, 0, 0}, {true, 1, 1}, {true, 0, 2}, {true, 0, 0},
	} {
		if !v.Find(tc.back, i == 0) || v.Match != tc.line {
			t.Fatalf("step %d: line %d", i, v.Match)
		}
		rows := v.Layout(log, 10, 3, false)
		col, match := v.Highlight(tc.line, rows[tc.line])
		if col != tc.col || match != log.Lines[tc.line][tc.col:tc.col+3] {
			t.Fatalf("step %d: column %d text %q", i, col, match)
		}
	}
	v.MoveTo(1)
	if v.Match != -1 || !v.Find(false, false) || v.Match != 1 {
		t.Fatal("manual scroll left the old search cursor active")
	}
	v.SetQuery("")
	if v.Find(false, true) || v.Match != -1 {
		t.Fatal("cleared query retained a hit")
	}
}

func TestMatchAcrossClustersAndWraps(t *testing.T) {
	var v Viewport
	for _, tc := range []struct {
		text, query string
		width, col  int
		first, next string
	}{
		{"日\tKelp", "kelp", 7, 6, "K", "elp"},
		{"ab日語", "日語", 4, 2, "日", "語"},
		{"abe\u0301Z", "\u0301z", 3, 2, "e\u0301", "Z"},
		{"a👩‍💻x", "💻X", 3, 1, "👩‍💻", "x"},
		{"a\tXYZ", "xyz", 6, 5, "X", "YZ"},
	} {
		log := review.JobLog{Lines: []string{tc.text}}
		v.Layout(log, tc.width, 2, false)
		v.SetQuery(tc.query)
		if !v.Find(false, true) {
			t.Fatalf("query %q", tc.query)
		}
		rows := v.Layout(log, tc.width, 2, false)
		col, first := v.Highlight(0, rows[0])
		tail, next := v.Highlight(1, rows[1])
		if col != tc.col || first != tc.first || tail != 0 || next != tc.next {
			t.Errorf("%q got %d:%q %d:%q", tc.text, col, first, tail, next)
		}
		if !v.Find(true, false) || !v.Find(false, false) {
			t.Fatalf("single match did not wrap for %q", tc.query)
		}
	}
}

func TestResizeKeepsActiveOccurrence(t *testing.T) {
	var v Viewport
	log := review.JobLog{Lines: []string{"hit" + strings.Repeat("a", 1000) + "Hit", "tail"}}
	v.Layout(log, 50, 8, false)
	v.SetQuery("hit")
	if !v.Find(false, true) || !v.Find(false, false) {
		t.Fatal("missing second occurrence")
	}
	for _, size := range [][2]int{{50, 8}, {45, 8}, {45, 1}, {120, 28}, {12, 3}, {50, 8}} {
		rows := v.Layout(log, size[0], size[1], false)
		var got string
		for i, row := range rows {
			_, s := v.Highlight(v.Top+i, row)
			got += s
		}
		if got != "Hit" {
			t.Fatalf("size %v: got %q", size, got)
		}
	}
}

func BenchmarkLogLayoutAndSearch(b *testing.B) {
	for _, tc := range []struct{ name, prefix string }{{"ascii", "abc"}, {"mixed", "abc日"}, {"tab", "abc\t"}} {
		lines := make([]string, 2500)
		for i := range lines {
			lines[i] = tc.prefix + strings.Repeat("ABCDefgh", 416)
		}
		log := review.JobLog{Lines: lines}
		b.Run(tc.name+"/layout", func(b *testing.B) {
			var v Viewport
			for b.Loop() {
				v.Reset()
				v.Layout(log, 110, 22, false)
			}
		})
		b.Run(tc.name+"/miss", func(b *testing.B) {
			var v Viewport
			v.Layout(log, 110, 22, false)
			v.SetQuery("needle")
			for b.Loop() {
				if v.Find(false, true) {
					b.Fatal("unexpected hit")
				}
			}
		})
	}
}
