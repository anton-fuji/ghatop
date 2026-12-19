package reviewui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func writeKeys(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path+".new", []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
}

func TestKeyConfig(t *testing.T) {
	dir := t.TempDir()
	config, keys, theme := filepath.Join(dir, "config.yaml"), filepath.Join(dir, "keys.yaml"), filepath.Join(dir, "theme.yaml")
	writeKeys(t, config, "keybindings:\n  file: keys.yaml\n  actions: {refresh: R}\n")
	writeKeys(t, keys, "preset: vim\nactions: {refresh: u, open: L}\nlogs: {next_error: J, previous_error: '[e'}\nprs: {graph: gx, down: k, up: j}\n")
	writeKeys(t, theme, "base: dark\n")
	var files themeFiles
	ui, err := files.prepare(config, theme, "")
	if err != nil {
		t.Fatal(err)
	}
	a := demoDashboard(t, "en", 120, 28)
	a.bind = ui.keys
	if !a.bind.vim || a.normalKey('k') != 'j' || a.normalKey('j') != 'k' || a.normalKey('g') != 0 || a.normalKey('w') != 0 {
		t.Fatal("preset/swap/old shortcut")
	}
	text := detailPress(t, a, "gx")
	if !a.detailFocus || a.checkView != graphPane || !strings.Contains(text, "GRAPH") {
		t.Fatal(text)
	}
	detailPress(t, a, "h")
	if got := detailPress(t, a, ":graph"); !strings.Contains(got, "gx") {
		t.Fatal(got)
	}
	detailPress(t, a, "\x1b?/gx")
	if !strings.Contains(dashboardText(t, a), "gx · :graph") {
		t.Fatal(dashboardText(t, a))
	}
	a.helpOpen = false
	a.runs.open = true
	a.runs.Apply(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Name: "CI"}}})
	if a.normalKey('R') != 'r' || a.normalKey('r') != 0 || a.normalKey('u') != 'u' || a.normalKey('L') != 'l' || a.normalKey('l') != 0 {
		t.Fatal("inline key precedence")
	}
	if got := dashboardText(t, a); !strings.Contains(got, "R Refresh") || !strings.Contains(got, "Enter/L") {
		t.Fatal(got)
	}
	synctest.Test(t, func(t *testing.T) {
		changes := files.watch(t.Context(), "", theme)
		synctest.Wait()
		writeKeys(t, keys, "preset: default\nactions: {open: X}\n")
		time.Sleep(time.Second)
		synctest.Wait()
		l := eventLoop{app: a}
		l.applyTheme(<-changes)
		if a.bind.vim || a.normalKey('X') != 'l' {
			t.Fatal("binding reload")
		}
		writeKeys(t, keys, "actions: {open: q}\n")
		time.Sleep(time.Second)
		synctest.Wait()
		l.applyTheme(<-changes)
		if a.normalKey('X') != 'l' || a.status != themeLoadError {
			t.Fatal("invalid reload changed keys")
		}
	})
}

func TestBadKeyFiles(t *testing.T) {
	dir := t.TempDir()
	config, keys := filepath.Join(dir, "config.yaml"), filepath.Join(dir, "keys.yaml")
	writeKeys(t, config, "keybindings: {file: keys.yaml}\n")
	if _, err := loadConfiguredTheme(config, ""); err == nil {
		t.Fatal("missing file")
	}
	for _, s := range []string{"preset: other", "prs: {open: j}", "actions: {open: q}", "actions: {open: Space+c}", "logs: {down: '[e'}", "logs: {next_error: gf}", "logs: {invalid: n}", "actions: {up: x, down: x}", "unknown: x", "preset: vim\n---\npreset: default"} {
		writeKeys(t, keys, s)
		if _, err := loadConfiguredTheme(config, ""); err == nil || !strings.Contains(err.Error(), "keybindings") {
			t.Fatalf("invalid %q: %v", s, err)
		}
	}
}

func TestCountAndPrefix(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.bind.vim = true
	a.runs.open = true
	runs := make([]review.RepositoryRun, 30)
	for i := range runs {
		runs[i].ID = int64(i + 1)
	}
	a.runs.Apply(actionsview.Result{Runs: runs})
	for _, tc := range []struct {
		keys  string
		index int
	}{{"5j", 5}, {"20G", 19}, {"10k", 9}, {"2gg", 1}, {"99999999j", 29}, {"gg", 0}, {"4\x1b", 0}, {"g\x1b", 0}, {" \x1b", 0}, {"\x17\x1b", 0}} {
		detailPress(t, a, tc.keys)
		if a.count != 0 || a.prefix != 0 || !a.runs.open || a.runs.Index != tc.index {
			t.Fatalf("%q got %d", tc.keys, a.runs.Index)
		}
	}
	a.runs.open = false
	if got := detailPress(t, a, "g"); !strings.Contains(got, "First row") || !strings.Contains(got, "Next tab") {
		t.Fatal(got)
	}
	detailPress(t, a, "\x1b3gt")
	if a.tab != filesTab || !a.detailFocus {
		t.Fatal("3gt")
	}
	detailPress(t, a, "h4gt\r")
	if a.jobLog == nil {
		t.Fatal("log")
	}
	a.bind.logs, _ = compileKeys(map[string]string{"next_error": "J", "back": "H"}, logsNames)
	detailPress(t, a, "J")
	if a.jobLog.ErrorIndex < 0 {
		t.Fatal("next error")
	}
	detailPress(t, a, "h")
	if a.jobLog == nil {
		t.Fatal("old binding active")
	}
	detailPress(t, a, "H")
	if a.jobLog != nil {
		t.Fatal("remapped back")
	}
}

func TestSharedSearchEditing(t *testing.T) {
	a := demoDashboard(t, "ja", 120, 28)
	detailPress(t, a, "4\r/alpha\r/\x15beta\r")
	if a.jobLog.Query != "beta" {
		t.Fatal(a.jobLog.Query)
	}
	detailPress(t, a, "/\x15日本 語\x17文\x01前\x05後\x08")
	if string(a.input) != "前日本 文" {
		t.Fatal(string(a.input))
	}
	press := func(k rune) { a.handleKey(t.Context(), k, nil, nil) }
	press(term.Up)
	press(term.Up)
	if string(a.input) != "alpha" {
		t.Fatal(string(a.input))
	}
	press(term.Down)
	press(term.Down)
	if string(a.input) != "前日本 文" {
		t.Fatal("draft lost")
	}
	detailPress(t, a, "\x1b:noh\r")
	if a.jobLog.Query != "" || a.prompt != noPrompt {
		t.Fatal("log :noh")
	}
	detailPress(t, a, "h")
	a.runs.open = true
	detailPress(t, a, "/main\x01branch:\x05 test\x17")
	if a.runs.Query != "branch:main " {
		t.Fatal(a.runs.Query)
	}
	detailPress(t, a, "\r/\x15")
	press(term.Up)
	if a.runs.Query != "branch:main " {
		t.Fatal(a.runs.Query)
	}
}

func TestRemappedRetryHints(t *testing.T) {
	for _, locale := range []string{"en", "ja"} {
		for _, size := range [][2]int{{32, 12}, {120, 28}} {
			a := linkApp(t)
			a.View.Locale, a.width, a.height = locale, size[0], size[1]
			retry := a.tr(" 再試行", " Retry")
			bind := func(keys map[string]string, names map[string]rune) scopeKeys {
				t.Helper()
				k, err := compileKeys(keys, names)
				if err != nil {
					t.Fatal(err)
				}
				return k
			}
			a.bind.actions = bind(map[string]string{"refresh": "j", "down": "r"}, actionsNames)
			a.bind.logs = bind(map[string]string{"refresh": "R"}, logsNames)
			a.runs.open = true
			a.runs.Err = review.ErrGitHubNetwork
			if !strings.Contains(dashboardText(t, a), "j"+retry) {
				t.Fatal("Actions retry hint remapped twice")
			}
			a.openRunLog(review.Check{RunID: 1, JobID: 4, Name: "test"})
			a.pages[a.jobLog.key()] = pageData{err: review.ErrGitHubNetwork}
			for _, repo := range []bool{true, false} {
				a.jobLog.repository = repo
				got := dashboardText(t, a)
				if strings.Count(got, "R"+retry) < 2 || strings.Contains(got, "r"+retry) {
					t.Errorf("%s %v repo=%t: missing remapped retry in body or footer", locale, size, repo)
				}
			}
			a.handleKey(t.Context(), 'r', nil, nil)
			if _, ok := a.pages[a.jobLog.key()]; !ok {
				t.Fatal("old key retried")
			}
			a.handleKey(t.Context(), 'R', nil, nil)
			if _, ok := a.pages[a.jobLog.key()]; ok {
				t.Fatal("displayed key did not retry")
			}
			a.jobLog = nil
			loop := newEventLoop(a, nil, nil, nil)
			loop.acceptRefresh(t.Context(), fetchResult{err: review.ErrGitHubNetwork})
			a.bind.prs = bind(map[string]string{"refresh": "gX"}, prsNames)
			if !strings.Contains(a.footerStatus(a.width), "gX"+retry) {
				t.Fatal("existing PR error ignored binding reload")
			}
		}
	}
}

func TestMissingRunHintsFollowVimTabKey(t *testing.T) {
	for _, tc := range []struct {
		vim       bool
		tab, want string
	}{{false, "gt", "4"}, {true, "gt", "4gt"}, {true, "T", "4T"}} {
		a := linkApp(t)
		a.bind.vim = tc.vim
		var err error
		a.bind.prs, err = compileKeys(map[string]string{"next_tab": tc.tab}, prsNames)
		if err != nil {
			t.Fatal(err)
		}
		a.openTab(checksTab)
		a.runReplaced = true
		for _, lang := range []string{"ja", "en"} {
			a.View.Locale = lang
			_, issue := a.currentLink()
			for _, hint := range []string{a.footerStatus(32), a.footerStatus(120), a.label(issue), a.label(a.failureSelectionIssue())} {
				if !strings.Contains(hint, tc.want) {
					t.Errorf("want %s in %q", tc.want, hint)
				}
			}
		}
		for _, key := range tc.want {
			a.handleKey(t.Context(), key, nil, nil)
		}
		if a.runReplaced || a.tab != checksTab {
			t.Fatalf("%q did not reselect", tc.want)
		}
	}
}

func TestConfiguredPRAndLogLabels(t *testing.T) {
	for _, locale := range []string{"ja", "en"} {
		for _, size := range [][2]int{{32, 12}, {120, 28}} {
			a := demoDashboard(t, locale, size[0], size[1])
			var err error
			a.bind.prs, err = compileKeys(map[string]string{"filter": "F", "back": "H", "zoom": "gZ"}, prsNames)
			if err != nil {
				t.Fatal(err)
			}
			a.bind.logs, err = compileKeys(map[string]string{"zoom": "Space+z"}, logsNames)
			if err != nil {
				t.Fatal(err)
			}
			a.lastRefresh = time.Now()
			if text := dashboardText(t, a); !strings.Contains(text, "F ") || strings.Contains(text, "f ") {
				t.Fatal(text)
			}
			if _, hint := a.emptyPRList(2); !strings.HasPrefix(hint, "F ") {
				t.Fatal(hint)
			}
			if text := detailPress(t, a, "gZ"); !strings.Contains(text, "gZ ") {
				t.Fatal(text)
			}
			detailPress(t, a, "gZ4\r")
			if text := detailPress(t, a, " z"); !strings.Contains(text, "Space+z ↙") || !a.zoom.active {
				t.Fatal(text)
			}
			found := false
			for _, target := range a.mouse.targets {
				if target.key == 'z' && target.area.Min.Y == 1 {
					l := newEventLoop(a, nil, nil, nil)
					l.handleInput(t.Context(), term.Event{Mouse: term.Mouse{Kind: term.MousePress, X: target.area.Min.X, Y: 1}})
					found = true
					break
				}
			}
			if !found || a.zoom.active {
				t.Fatal("restore target did not match zoom label")
			}
			detailPress(t, a, "h1")
			a.View.Filter = review.Passing
			for _, width := range []int{24, 32, 120} {
				if got := a.refreshStatus(width); !strings.HasPrefix(got, "H ") {
					t.Fatal(got)
				}
			}
			detailPress(t, a, "H")
			if a.detailFocus {
				t.Fatal("configured back key ignored")
			}
		}
	}
}

func TestReplayConfiguredSpace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := demoDashboard(t, "en", 120, 28)
		a.bind.vim = true
		var err error
		a.bind.prs, err = compileKeys(map[string]string{"refresh": "Space+x", "next_tab": "Space+t"}, prsNames)
		if err != nil {
			t.Fatal(err)
		}
		detailPress(t, a, "gr")
		updates := 0
		key := func(keys string) {
			for _, k := range keys {
				a.handleKey(t.Context(), k, func(bool) { updates++ }, nil)
			}
		}
		key(" x")
		if updates != 1 || a.replay.playing || a.replay.spaceTimeout != nil {
			t.Fatal("shortcut toggled replay or missed refresh")
		}
		key(" \x1b")
		if !a.inReplay() || a.replay.playing || a.replay.spaceTimeout != nil {
			t.Fatal("Esc did not cancel Space")
		}
		key(" ")
		if a.replay.spaceTimeout == nil {
			t.Fatal("missing playback timer")
		}
		l := newEventLoop(a, nil, nil, nil)
		l.next(t.Context(), nil, nil)
		if !a.replay.playing || a.replay.spaceTimeout != nil {
			t.Fatal("Space did not start playback")
		}
		key("3 t")
		if a.tab != filesTab || a.count != 0 || a.replay.spaceTimeout != nil {
			t.Fatal("counted shortcut was lost")
		}
	})
}

func TestHelpUsesBindingsOfEachPane(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	var err error
	a.bind.prs, err = compileKeys(map[string]string{"open": "L", "filter": "F", "back": "H", "zoom": "gZ"}, prsNames)
	if err != nil {
		t.Fatal(err)
	}
	a.bind.logs, err = compileKeys(map[string]string{"back": "B", "zoom": "Z", "next_error": "J", "refresh": "R"}, logsNames)
	if err != nil {
		t.Fatal(err)
	}
	if got := a.bind.prs.hints("Space h/l jk Esc"); got != "Space H/L jk Esc" {
		t.Fatal(got)
	}
	for _, input := range []string{"", "4\r"} {
		detailPress(t, a, input)
		labels := map[string]bool{}
		for _, row := range a.helpRows(72) {
			labels[row.keys] = true
		}
		for _, label := range []string{"Space l · :lang", "F · r", "gZ · :zoom", "Z · :zoom", "H / L", "B / Esc", "[e / J", "R"} {
			if !labels[label] {
				t.Errorf("missing %q in %q", label, input)
			}
		}
	}
}
