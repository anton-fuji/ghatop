package reviewui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func TestBindingIndex(t *testing.T) {
	if len(keymap.byAction) != len(bindings) {
		t.Fatal("duplicate binding action")
	}
	for _, b := range keymap.byAction {
		if b.name != "" {
			for _, name := range append([]string{b.name}, b.aliases...) {
				var a app
				a.openPrompt(commandPrompt, name)
				if action, run := a.commandKey('\r'); !run || action != b.action {
					t.Errorf(":%s produced %d, want %d", name, action, b.action)
				}
			}
		}
		if b.key == 0 {
			continue
		}
		if b.clickable && keymap.footer[shortcut(b.action)] != b.action {
			t.Errorf("missing mouse binding for %q", shortcut(b.action))
		}
		var a app
		if b.prefix != 0 && a.normalKey(b.prefix) != 0 {
			t.Errorf("early execution for %s", shortcut(b.action))
		}
		// Space starts a sequence outside replay.
		if b.key == ' ' && b.prefix == 0 {
			continue
		}
		if got := a.normalKey(b.key); got != b.action || a.prefix != 0 {
			t.Errorf("%s resolved to %d, want %d", shortcut(b.action), got, b.action)
		}
	}
}

func TestFooterNavigationOnly(t *testing.T) {
	for _, action := range []rune{sendCI, 19, 'q', writeAndQuit} {
		b := keymap.byAction[action]
		if !b.explicit || b.clickable {
			t.Errorf(":%s must require explicit keyboard confirmation", b.name)
		}
	}
	var m mouseState
	m.footerTargets(0, 0, 100, "Space+c :ci-send :w Ctrl+S :wq q :q")
	if len(m.targets) != 0 {
		t.Fatalf("dangerous footer targets: %v", m.targets)
	}
	m.footerTargets(0, 0, 100, "gw gr Space+b Esc")
	want := []rune{toggleGraph, toggleReplay, toggleBooth, 27}
	if len(m.targets) != len(want) {
		t.Fatal(m.targets)
	}
	for i, v := range want {
		if m.targets[i].key != v {
			t.Errorf("target %d: %v", i, m.targets[i])
		}
	}
}

func TestModalInputPrecedence(t *testing.T) {
	a := mouseApp()
	refreshes := 0
	var edit string
	press := func(keys string) {
		t.Helper()
		for _, key := range keys {
			if a.handleKey(t.Context(), key, func(auto bool) {
				if auto {
					t.Fatal("manual refresh flagged automatic")
				}
				refreshes++
			}, func(text string) { edit = text }, nil) {
				t.Fatalf("unexpected quit with %q", keys)
			}
		}
	}
	press("K?j")
	if !a.titleOpen || !a.helpOpen || a.helpTop != 1 || a.titleTop != 0 {
		t.Fatal("help scroll leaked to title")
	}
	press("qrj")
	if a.helpOpen || !a.titleOpen || a.titleTop != 1 || refreshes != 0 {
		t.Fatal("help or title input leaked")
	}
	press("Kg?\x1b")
	if a.titleOpen || a.helpOpen || a.prefix != 0 {
		t.Fatal("stale prefix after help")
	}
	press("/PR\r")
	if a.query != "pr" || a.detailFocus {
		t.Fatal("search did not return to list")
	}
	press("n")
	if a.selected != 2 {
		t.Fatal("next match")
	}
	press("N:noh\r")
	if a.query != "" || a.selected != 1 {
		t.Fatal("previous match or clear search")
	}
	press(" a  Edit q?  \r")
	if edit != "Edit q?" || a.helpOpen {
		t.Fatal("prompt consumed shortcut")
	}
	press("r4gw b")
	if refreshes != 1 || a.checkView != boothPane {
		t.Fatal("failed to enter booth")
	}
	press(" b")
	if a.checkView != graphPane {
		t.Fatal("booth did not restore graph")
	}
	press("gr ")
	if !a.inReplay() || a.prefix != 0 {
		t.Fatal("replay Space started a shortcut")
	}
	press("\x1bh")
	if a.detailFocus || a.checkView != summaryPane {
		t.Fatal("failed to return from replay")
	}
}

func TestSaveAndQuitRequiresCompletion(t *testing.T) {
	a := mouseApp()
	a.Path = filepath.Join(t.TempDir(), "review.json")
	a.openPrompt(commandPrompt, "w")
	// Select :wq while :w is an exact match only for a different action.
	for i, match := range commandMatches("w", a.View.Locale) {
		if match.action == writeAndQuit {
			a.commandIndex = i
			break
		}
	}
	if a.handleKey(t.Context(), '\r', nil, nil, nil) || a.prompt != commandPrompt || string(a.input) != "wq" {
		t.Fatal("first Enter must only complete :wq")
	}
	if _, err := os.Stat(a.Path); !os.IsNotExist(err) {
		t.Fatalf("completion wrote a file: %v", err)
	}
	if !a.handleKey(t.Context(), '\r', nil, nil, nil) {
		t.Fatal("confirmed :wq did not exit")
	}
	if _, err := review.Load(a.Path); err != nil {
		t.Fatal(err)
	}
}

func TestFooterHintsMatchBindings(t *testing.T) {
	a := mouseApp()
	a.openTab(checksTab)
	a.Agent = "test"
	for _, locale := range []string{"ja", "en"} {
		a.View.Locale = locale
		hints := a.footerHints(180)
		for _, key := range []string{"Enter", "gw", "gr", "Space+b", "Space+c", "K"} {
			if !strings.Contains(hints, key) {
				t.Errorf("%q missing from %q", key, hints)
			}
		}
	}
	if got := a.normalKey(23); got != 0 || a.normalKey(term.Left) != term.Left {
		t.Fatal("Ctrl+W Left")
	}
}

func TestNavigationViaBindings(t *testing.T) {
	a := mouseApp()
	a.pages = map[pageKey]pageData{{tab: filesTab, pr: a.selected}: {files: make([]review.ChangedFile, 2)}}
	press := func(keys string) {
		t.Helper()
		for _, k := range keys {
			if a.handleKey(t.Context(), k, nil, nil, nil) {
				t.Fatalf("unexpected exit on %q", keys)
			}
		}
	}
	press("j\t")
	if !a.detailFocus || a.selected != 2 {
		t.Fatal("Tab lost selection")
	}
	press("\thk\r")
	if !a.detailFocus || a.selected != 1 {
		t.Fatal("Enter lost selection")
	}
	press("gT")
	if a.tab != checksTab {
		t.Fatal("previous tab did not wrap")
	}
	press("gt")
	if a.tab != overviewTab {
		t.Fatal("next tab did not wrap")
	}
	press("3]")
	if a.fileIndex != 1 {
		t.Fatal("next file")
	}
	press("[")
	if a.fileIndex != 0 {
		t.Fatal("previous file")
	}
	press("4]}")
	if a.checkChoice == "" {
		t.Fatal("no job selected")
	}
	press("\r")
	if a.jobLog == nil || a.jobLog.target().Key() != a.checkChoice {
		t.Fatal("opened a different job")
	}
	press("\x1b\x1b")
	if a.jobLog != nil || a.detailFocus {
		t.Fatal("Esc did not return to list")
	}
	press("fl")
	if a.View.Filter != review.All || !a.detailFocus {
		t.Fatal("filter and focus")
	}
}
