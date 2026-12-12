package reviewui

import (
	"fmt"
	"io"
	"strings"

	"github.com/anton-fuji/ghatop/screen"
)

func themeRenderer(out io.Writer, theme, term, colorTerm string, colors map[int]themeColor) (*screen.Renderer, error) {
	if theme != "" && theme != "terminal" && theme != "dark" {
		return nil, fmt.Errorf("unknown theme %q (choose terminal or dark)", theme)
	}
	palette := make(map[int]screen.RGB)
	builtInRGB := terminalPalette(term, colorTerm)
	if theme == "dark" {
		for id, rgb := range builtInRGB {
			palette[id+256] = rgb
		}
	}
	overrides := make(map[int]int, len(colors))
	for role, color := range colors {
		if color.rgb != nil && builtInRGB != nil {
			id := 1024 + role
			palette[id] = *color.rgb
			overrides[role] = id
		} else {
			overrides[role] = color.ansi
		}
	}
	if value, ok := overrides[tabFG]; ok {
		overrides[tabKeyFG] = value
	}
	resolve := func(role, fallback int, background bool) int {
		if value, ok := overrides[role]; ok {
			return value
		}
		if value, ok := overrides[fallback]; ok {
			return value
		}
		if theme != "dark" {
			if background {
				return 0
			}
			return terminalForeground(fallback)
		}
		if _, ok := builtInRGB[fallback]; ok {
			return fallback + 256
		}
		return fallback
	}
	mapStyle := func(s screen.Style) screen.Style {
		s.FG = resolve(s.FG, fallbackRole(s.FG), false)
		s.BG = resolve(s.BG, fallbackRole(s.BG), true)
		return s
	}
	return screen.NewRendererWithMappedPalette(out, mapStyle, palette), nil
}

func fallbackRole(role int) int {
	switch role {
	case selectionBG, tabBG:
		return active
	case tabFG:
		return ink
	case tabKeyFG:
		return link
	case popupBG:
		return chrome
	case additionFG:
		return green
	case deletionFG:
		return red
	default:
		return role
	}
}

func terminalForeground(role int) int {
	switch role {
	case muted, rule:
		return 9 // bright black
	case red:
		return 2
	case green:
		return 3
	case yellow:
		return 4
	default:
		// Keep headings and key hints legible using the terminal's own foreground.
		return 0
	}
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
