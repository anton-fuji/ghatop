package reviewui

import (
	"fmt"
	"io"
	"strings"

	"github.com/anton-fuji/ghatop/screen"
)

func themeRenderer(out io.Writer, theme, term, colorTerm string) (*screen.Renderer, error) {
	switch theme {
	case "", "terminal":
		return screen.NewRendererWithStyleMap(out, terminalStyle), nil
	case "dark":
		return screen.NewRendererWithTrueColor(out, terminalPalette(term, colorTerm)), nil
	default:
		return nil, fmt.Errorf("unknown theme %q (choose terminal or dark)", theme)
	}
}

func terminalStyle(s screen.Style) screen.Style {
	s.BG = 0 // Let the terminal paint its own background, including under popups.
	switch s.FG {
	case muted, rule:
		s.FG = 9 // bright black
	case red:
		s.FG = 2
	case green:
		s.FG = 3
	case yellow:
		s.FG = 4
	default:
		// Keep headings and key hints legible using the terminal's own foreground.
		s.FG = 0
	}
	return s
}

func terminalPalette(term, colorTerm string) map[int]screen.RGB {
	term = strings.ToLower(term)
	if term == "dumb" {
		return nil
	}
	switch strings.ToLower(colorTerm) {
	case "truecolor", "24bit":
	default:
		if !strings.HasSuffix(term, "-direct") && !strings.HasSuffix(term, "-truecolor") {
			return nil
		}
	}
	return map[int]screen.RGB{
		base:   {R: 0x0e, G: 0x15, B: 0x1b},
		chrome: {R: 0x17, G: 0x23, B: 0x2b},
		active: {R: 0x22, G: 0x37, B: 0x46},
		rule:   {R: 0x33, G: 0x47, B: 0x54},
		wire:   {R: 0x70, G: 0x8b, B: 0x9d},
		link:   {R: 0x83, G: 0xc7, B: 0xef},
		ink:    {R: 0xe6, G: 0xed, B: 0xf3},
		muted:  {R: 0xa9, G: 0xba, B: 0xc7},
		red:    {R: 0xff, G: 0x82, B: 0x88},
		green:  {R: 0x79, G: 0xd8, B: 0xab},
		yellow: {R: 0xe8, G: 0xbf, B: 0x81},
	}
}
