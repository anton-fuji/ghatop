package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

func TestHelpSearch(t *testing.T) {
	for _, locale := range []string{"ja", "en"} {
		t.Run(locale, func(t *testing.T) {
			a := mouseApp()
			a.width, a.height, a.View.Locale = 32, 12, locale
			a.query = "pr"
			press := func(keys string) string {
				t.Helper()
				for _, key := range keys {
					if a.handleKey(t.Context(), key, nil, nil) {
						t.Fatalf("quit while typing %q", keys)
					}
				}
				return dashboardText(t, a)
			}
			original := press("")
			help := press("?jj")
			if !strings.Contains(help, a.tr("/検索", "/Find")) {
				t.Fatal(help)
			}
			for _, query := range []string{"gd", "前回成功", "Previous SUCCESS", ":failure-diff"} {
				frame := press("/" + query)
				if !strings.Contains(frame, "gd · :failure-diff") || strings.Contains(frame, a.tr("移動", "Navigation")) {
					t.Fatalf("%q did not narrow help: %s", query, frame)
				}
				if got := press("\x1b"); got != help {
					t.Fatalf("did not restore scroll: %s", got)
				}
			}
			if got := press("/Space+c無"); !strings.Contains(got, a.tr("該当なし", "No matches")) {
				t.Fatal(got)
			}
			if got := press("\x7f"); !strings.Contains(got, "Space c") {
				t.Fatal(got)
			}
			press("\x15log\rj")
			if a.helpTop != 1 || a.prefix != 0 || a.query != "pr" {
				t.Fatalf("helpTop=%d prefix=%d PR query=%q", a.helpTop, a.prefix, a.query)
			}
			if got := press("\x1b\x1b"); got != original {
				t.Fatalf("dashboard changed: %s", got)
			}
			press("?/quit\r?")
			if a.helpOpen || a.helpSearch.active || !strings.Contains(press("?"), a.tr("移動", "Navigation")) {
				t.Fatal("search persisted across help sessions")
			}
		})
	}
}

func TestHelpSearchFitsPopup(t *testing.T) {
	for _, locale := range []string{"en", "ja"} {
		a := mouseApp()
		a.View.Locale = locale
		for _, row := range a.helpRows(popupWidth(22) - 4) {
			if screen.TextWidth(row.keys) > popupWidth(22)-4 {
				t.Errorf("shortcut extends beyond popup: %q", row.keys)
			}
		}
		for w := 22; w <= 120; w++ {
			width := popupWidth(w)
			for _, state := range []helpSearchState{{}, {active: true}, {active: true, editing: true}} {
				a.helpSearch = state
				if hint := a.helpHint(width - 2); screen.TextWidth(hint) > width-2 {
					t.Errorf("%d: hint overflows %q", w, hint)
				}
			}
			a.helpSearch.query = []rune(strings.Repeat("長", 60) + "尾")
			a.helpSearch.cursor = len(a.helpSearch.query)
			title := a.helpSearch.title(width - 6)
			if screen.TextWidth(title) > width-6 || !strings.Contains(title, "尾") {
				t.Errorf("%d: search clipped %q", w, title)
			}
		}
		a.helpSearch.query = nil
		a.handleHelpSearch(term.Down)
		if a.helpTop != 1 {
			t.Fatal("arrow or wheel scroll ignored in help search")
		}
	}
}
