package reviewui

import (
	"testing"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func TestPalettePrefersExactAliasesAndSearchesLocalizedLabels(t *testing.T) {
	for _, test := range []struct {
		query, locale, name string
	}{
		{"q", "en", "q"},
		{"diff", "en", "files"},
		{"失敗", "ja", "ci-send"},
		{"chec", "en", "checks"},
	} {
		got := commandMatches(test.query, test.locale)
		if len(got) == 0 || got[0].name != test.name {
			t.Errorf("query %q returned %+v, want %s first", test.query, got, test.name)
		}
	}
}

func TestPaletteDoesNotSendOrQuitFromImplicitPartialMatch(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}}
	a.openPrompt(commandPrompt, "ci-s")
	a.commandKey(term.Down)
	if action, run := a.commandKey('\r'); run || action != 0 || string(a.input) != "ci-send" {
		t.Fatalf("implicit partial match was not completed safely: action=%d run=%t input=%q", action, run, a.input)
	}
	if action, run := a.commandKey('\r'); !run || action != sendCI {
		t.Fatalf("explicitly completed CI command did not execute: action=%d run=%t", action, run)
	}
	a.openPrompt(commandPrompt, "quit")
	if action, run := a.commandKey('\r'); !run || action != 'q' {
		t.Fatalf("existing exact :quit alias did not execute: action=%d run=%t", action, run)
	}
	for query, complete := range map[string]string{"ci-s": "ci-send", "qui": "q"} {
		a.openPrompt(commandPrompt, query)
		a.commandKey(14)
		a.commandKey(16)
		if action, run := a.commandKey('\r'); run || action != 0 || string(a.input) != complete {
			t.Fatalf("navigating a partial :%s executed instead of completing: action=%d run=%t input=%q", query, action, run, a.input)
		}
	}
}

func TestPaletteNavigationAndCompletion(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}}
	a.openPrompt(commandPrompt, "")
	a.commandKey(term.Down)
	a.commandKey('\t')
	if string(a.input) != "checks" || a.cursor != len("checks") {
		t.Fatalf("completion did not use selected command: %q", a.input)
	}
	if action, run := a.commandKey('\r'); !run || action != '4' {
		t.Fatalf("completed check command did not execute: action=%d run=%t", action, run)
	}
}
