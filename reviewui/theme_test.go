package reviewui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/screen"
)

func TestThemeRenderer(t *testing.T) {
	canvas := screen.New(3, 1, nil)
	canvas.Text(0, 0, 1, "A", style(red, active, true))
	canvas.Text(1, 0, 1, "B", style(ink, chrome, false))
	canvas.Text(2, 0, 1, "C", style(muted, base, false))
	for _, tc := range []struct {
		theme, colorTerm, want string
	}{
		{"", "truecolor", "\x1b[0;1;31mA\x1b[0mB\x1b[0;90mC"},
		{"terminal", "", "\x1b[0;1;31mA\x1b[0mB\x1b[0;90mC"},
		{"dark", "truecolor", ";48;2;34;55;70mA"},
		{"dark", "", ";48;5;236mA"},
	} {
		var out bytes.Buffer
		renderer, err := themeRenderer(&out, tc.theme, "xterm-256color", tc.colorTerm, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := renderer.Draw(canvas); err != nil {
			t.Fatal(err)
		}
		if draw := out.String(); !strings.Contains(draw, tc.want) {
			t.Errorf("theme %q, COLORTERM %q: expected %q in %q", tc.theme, tc.colorTerm, tc.want, draw)
		}
		out.Reset()
		if err := renderer.Draw(canvas); err != nil || out.Len() != 0 {
			t.Errorf("theme %q repainted unchanged frame: %q, %v", tc.theme, out.String(), err)
		}
	}
	if _, err := themeRenderer(&bytes.Buffer{}, "invalid", "", "", nil); err == nil {
		t.Error("unknown theme was accepted")
	}
}

func TestTerminalPalette(t *testing.T) {
	for _, tc := range []struct {
		term      string
		colorTerm string
		wantRGB   bool
	}{
		{term: "xterm-256color"},
		{term: "xterm-256color", colorTerm: "truecolor", wantRGB: true},
		{term: "screen-256color", colorTerm: "24BIT", wantRGB: true},
		{term: "xterm-direct", wantRGB: true},
		{term: "tmux-truecolor", wantRGB: true},
		{term: "dumb", colorTerm: "truecolor"},
		{term: "vt100", colorTerm: "256color"},
	} {
		palette := terminalPalette(tc.term, tc.colorTerm)
		if got := palette != nil; got != tc.wantRGB {
			t.Errorf("TERM=%q COLORTERM=%q: truecolor = %t, want %t", tc.term, tc.colorTerm, got, tc.wantRGB)
		}
		if palette != nil {
			bg := palette[base]
			if bg.R != 0x0e || bg.G != 0x15 || bg.B != 0x1b {
				t.Errorf("TERM=%q COLORTERM=%q: unexpected base color %+v", tc.term, tc.colorTerm, bg)
			}
		}
	}
}

func TestThemeFileOverrides(t *testing.T) {
	config, err := decodeTheme(strings.NewReader("base: dark\ncolors:\n  selection_background: 236\n  active_tab_foreground: default\n  diff_added: '#00ff00'\n"))
	if err != nil || config.Base != "dark" {
		t.Fatalf("decode theme: %+v, %v", config, err)
	}
	canvas := screen.New(2, 1, nil)
	canvas.Text(0, 0, 1, "+", style(additionFG, selectionBG, true))
	canvas.Text(1, 0, 1, "T", style(tabFG, base, false))
	for _, tc := range []struct {
		colorTerm, added, tab string
	}{
		{"truecolor", ";38;2;0;255;0;48;5;236m+", "\x1b[0;48;2;14;21;27mT"},
		{"", ";38;5;46;48;5;236m+", "\x1b[0;48;5;232mT"},
	} {
		var out bytes.Buffer
		renderer, err := themeRenderer(&out, config.Base, "xterm-256color", tc.colorTerm, config.Colors)
		if err != nil {
			t.Fatal(err)
		}
		if err := renderer.Draw(canvas); err != nil {
			t.Fatal(err)
		}
		if draw := out.String(); !strings.Contains(draw, tc.added) || !strings.Contains(draw, tc.tab) {
			t.Errorf("COLORTERM %q: unexpected styles %q", tc.colorTerm, draw)
		}
	}
}

func TestInvalidThemeFile(t *testing.T) {
	for _, text := range []string{
		"base: neon\n",
		"colour: blue\n",
		"colors:\n  typo: blue\n",
		"colors:\n  foreground: 256\n",
		"colors:\n  foreground: [bold, green]\n",
		"colors: {}\n---\ncolors: {}\n",
	} {
		if _, err := decodeTheme(strings.NewReader(text)); err == nil {
			t.Errorf("accepted invalid theme %q", text)
		}
	}
}

func TestConfiguredTheme(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.yaml")
	referenced := filepath.Join(dir, "night.yaml")
	if got, err := loadConfiguredTheme(config, ""); err != nil || len(got.Colors) != 0 {
		t.Fatalf("missing config: %+v, %v", got, err)
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(referenced, "base: dark\ncolors:\n  failure: red\n  success: green\n")
	write(config, "theme:\n  file: night.yaml\n  base: terminal\n  colors:\n    failure: default\n")
	got, err := loadConfiguredTheme(config, "")
	if err != nil || got.Base != "terminal" || len(got.Colors) != 2 ||
		got.Colors[red].ansi != 0 || got.Colors[green].ansi != ansiColors["green"] {
		t.Fatalf("merged theme: %+v, %v", got, err)
	}

	write(config, "theme:\n  file: missing.yaml\n")
	if _, err := loadConfiguredTheme(config, ""); err == nil || !strings.Contains(err.Error(), "missing.yaml") {
		t.Fatalf("expected a missing reference error, got %v", err)
	}

	got, err = loadConfiguredTheme(config, referenced)
	if err != nil || got.Base != "dark" || got.Colors[red].ansi != ansiColors["red"] {
		t.Fatalf("explicit theme file: %+v, %v", got, err)
	}
}

func TestActiveTabColorOnNumericTab(t *testing.T) {
	color, err := parseThemeColor("#223344")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	renderer, err := themeRenderer(&out, "terminal", "xterm-256color", "truecolor", map[int]themeColor{tabFG: color})
	if err != nil {
		t.Fatal(err)
	}
	canvas := screen.New(24, 1, nil)
	a := app{tab: checksTab}
	a.drawTabs(canvas, 2, 0, 22, false)
	if err := renderer.Draw(canvas); err != nil {
		t.Fatal(err)
	}
	if draw := out.String(); !strings.Contains(draw, "\x1b[0;1;38;2;34;51;68m›4") {
		t.Fatalf("numeric active tab missing configured foreground: %q", draw)
	}
}

func TestMouseConfiguration(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.yaml")
	other := filepath.Join(dir, "custom.yaml")
	if err := os.WriteFile(other, []byte("base: dark\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		text     string
		override string
		cli      *bool
		want     bool
	}{
		{"", "", nil, true},
		{"theme: {}\n", "", nil, true},
		{"mouse: false\n", "", nil, false},
		{"mouse: false\ntheme:\n  file: custom.yaml\n", "", nil, false},
		{"mouse: false\ntheme:\n  file: missing.yaml\n", other, nil, false},
		{"mouse: false\ntheme:\n  colors:\n    invalid: [red]\n", other, new(true), true},
		{"mouse: true\n", other, new(false), false},
	} {
		if err := os.WriteFile(config, []byte(tc.text), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := loadConfiguredTheme(config, tc.override)
		if err != nil || got.mouseEnabled(tc.cli) != tc.want {
			t.Errorf("config %q, override %q: got %v, want %v (err %v)", tc.text, tc.override, got.mouseEnabled(tc.cli), tc.want, err)
		}
		if tc.override != "" && got.Base != "dark" {
			t.Errorf("theme override lost: %+v", got)
		}
	}
	if err := os.WriteFile(config, []byte("mouse: typo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfiguredTheme(config, ""); err == nil {
		t.Error("accepted invalid mouse setting")
	}
}
