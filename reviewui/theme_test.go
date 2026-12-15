package reviewui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/review"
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

func TestRunSelectionPalette(t *testing.T) {
	for _, tc := range []struct {
		theme, colorTerm, colorFGBG, background, accent, branch string
	}{
		{"aurora", "truecolor", "", "48;2;40;52;87", "38;2;125;207;255", "38;2;187;154;247"},
		{"light", "truecolor", "", "48;2;220;232;255", "38;2;0;94;135", "38;2;104;58;160"},
		{"aurora", "", "", "48;5;", "38;5;", "38;5;"},
		{"light", "", "", "48;5;", "38;5;", "38;5;"},
		{"dark", "truecolor", "", "48;2;34;55;70", "38;2;131;199;239", "38;2;131;199;239"},
		{"terminal", "truecolor", "", "48;5;236", "38;5;253", ""},
		{"", "", "0;15", "48;5;253", "38;5;234", ""},
	} {
		t.Setenv("COLORFGBG", tc.colorFGBG)
		var out bytes.Buffer
		config, err := parseTheme(tc.theme, nil)
		if err != nil {
			t.Fatal(err)
		}
		renderer, err := themeRenderer(&out, config.Base, "xterm-256color", tc.colorTerm, config.Colors)
		if err != nil {
			t.Fatal(err)
		}
		a := demoDashboard(t, "ja", 120, 28)
		row := actionsview.Row{Name: "CI", Branch: "main", Event: "push", Conclusion: "success", State: review.Passing, Duration: func(time.Time) time.Duration { return time.Minute }}
		a.runs.Rows = []actionsview.Row{row, row}
		for _, index := range []int{0, 1, -1} {
			a.runs.Missing = index < 0
			a.runs.Index = max(0, index)
			c := screen.New(120, 28, nil)
			a.drawRuns(c)
			out.Reset()
			if err := renderer.Draw(c); err != nil {
				t.Fatal(err)
			}
			data := out.String()
			if strings.ContainsAny(data, "❯❮") || strings.Contains(data, ";4m") || strings.Contains(data, ";4;") {
				t.Fatal("obsolete selection decoration")
			}
			marked := 0
			for _, line := range strings.Split(data, ";1H") {
				if !strings.Contains(line, "▌") {
					if strings.Contains(line, tc.background) {
						t.Fatalf("%q: unselected row has highlight: %q", tc.theme, line)
					}
					continue
				}
				marked++
				for _, part := range []string{tc.accent, tc.branch, tc.background, "CI", "main", "01:00"} {
					if !strings.Contains(line, part) {
						t.Fatalf("%q missing %q in %q", tc.theme, part, line)
					}
				}
			}
			if (index < 0 && marked != 0) || (index >= 0 && marked != 1) {
				t.Fatalf("%q: selection %d marked %d rows", tc.theme, index, marked)
			}
		}
	}
}

func TestRunSelectionOverrides(t *testing.T) {
	config, err := parseTheme("aurora", map[string]string{"branch": "magenta", "selection_background": "236"})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	r, err := themeRenderer(&out, config.Base, "xterm-256color", "truecolor", config.Colors)
	if err != nil {
		t.Fatal(err)
	}
	c := screen.New(4, 1, nil)
	c.Text(0, 0, 4, "main", style(branchFG, runSelectionBG, true))
	if err := r.Draw(c); err != nil || !strings.Contains(out.String(), "[0;1;35;48;5;236mmain") {
		t.Fatalf("override: %q, %v", out.String(), err)
	}
}

func TestTransparentRunSelection(t *testing.T) {
	for _, theme := range []string{"terminal", "light", "aurora", "dark"} {
		config, err := parseTheme(theme, map[string]string{"selection_background": "default"})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		r, err := themeRenderer(&out, theme, "xterm-256color", "truecolor", config.Colors)
		if err != nil {
			t.Fatal(err)
		}
		c := screen.New(1, 1, nil)
		c.Text(0, 0, 1, "▌", style(link, runSelectionBG, true))
		if err := r.Draw(c); err != nil || strings.Contains(out.String(), ";48;") || !strings.Contains(out.String(), "▌") {
			t.Fatalf("%s: %q, %v", theme, out.String(), err)
		}
	}
}

func TestConfiguredActionColors(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(filepath.Join(dir, "colors.yaml"), []byte("base: aurora\ncolors: {selection_marker: red, selection_foreground: white, branch: yellow, success: green}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte(`theme:
  file: colors.yaml
  colors:
    selection_background: 236
    selection_marker: cyan
    selection_branch: magenta
    key_hint: bright-blue
`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfiguredTheme(config, "")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	renderer, err := themeRenderer(&out, cfg.Base, "xterm-256color", "truecolor", cfg.Colors)
	if err != nil {
		t.Fatal(err)
	}
	a := demoDashboard(t, "en", 120, 28)
	row := actionsview.Row{Name: "Build", Branch: "main", Event: "push", State: review.Passing, Duration: func(time.Time) time.Duration { return time.Minute }}
	a.runs.Rows = []actionsview.Row{row, row}
	c := screen.New(120, 28, nil)
	a.drawRuns(c)
	if err := renderer.Draw(c); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[0;1;36;48;5;236m▌", "[0;1;32;48;5;236m✓", "[0;1;37;48;5;236mBuild", "[0;1;35;48;5;236mmain", "[0;33mmain", "[0;1;94mEnter"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}
