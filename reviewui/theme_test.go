package reviewui

import (
	"bytes"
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
		renderer, err := themeRenderer(&out, tc.theme, "xterm-256color", tc.colorTerm)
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
	if _, err := themeRenderer(&bytes.Buffer{}, "invalid", "", ""); err == nil {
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
