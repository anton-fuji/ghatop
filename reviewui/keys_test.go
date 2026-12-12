package reviewui

import (
	"slices"
	"testing"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func TestVimKeySequences(t *testing.T) {
	keys := []struct {
		runes  []rune
		action rune
	}{
		{[]rune("gg"), term.Home},
		{[]rune("G"), term.End},
		{[]rune("gt"), nextPageTab},
		{[]rune("gT"), previousPageTab},
		{[]rune("gw"), toggleGraph},
		{[]rune(" a"), openEditor},
		{[]rune(" b"), toggleBooth},
		{[]rune(" l"), toggleLanguage},
		{[]rune{23, 'w'}, '\t'},
		{[]rune{'g', 27}, 0},
	}
	for _, test := range keys {
		var a app
		for _, key := range test.runes[:len(test.runes)-1] {
			if got := a.normalKey(key); got != 0 {
				t.Errorf("%q prefix executed %d early", test.runes, got)
			}
		}
		if got := a.normalKey(test.runes[len(test.runes)-1]); got != test.action || a.prefix != 0 {
			t.Errorf("%q produced %d with pending prefix %q", test.runes, got, a.prefix)
		}
	}
}

func TestSearchCanFindPassingPRAcrossCIFilter(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}, prs: []review.PR{
		{Number: 2, Checks: []review.Check{{State: review.Failing}}},
		{Number: 1, Checks: []review.Check{{State: review.Passing}}},
	}}
	a.query = "#1"
	matches := a.visible()
	if !slices.EqualFunc(matches, []review.PR{{Number: 1}}, func(a, b review.PR) bool { return a.Number == b.Number }) {
		t.Fatalf("unexpected matches: %+v", matches)
	}
	a.query = ""
	matches = a.visible()
	if len(matches) != 1 || matches[0].Number != 2 {
		t.Fatalf("CI filter was lost: %+v", matches)
	}
}
