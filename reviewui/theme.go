package reviewui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/anton-fuji/ghatop/screen"
)

// Only the selected Actions or Jobs row receives a background in these presets.
var themePresets = map[string]map[int]uint32{
	"aurora": {
		runSelectionBG: 0x283457,
		link:           0x7dcfff, branchFG: 0xbb9af7, green: 0x9ece6a, red: 0xf7768e, yellow: 0xe0af68,
		muted: 0x9aa5bb, rule: 0x56637d, wire: 0x899bbb,
	},
	"light": {
		runSelectionBG: 0xdce8ff,
		link:           0x005e87, branchFG: 0x683aa0, green: 0x176437, red: 0xb21e40, yellow: 0x895000,
		muted: 0x515d70, rule: 0x8592a4, wire: 0x566580,
	},
}

func validTheme(name string) bool {
	return name == "" || name == "terminal" || name == "dark" || themePresets[name] != nil
}

func themeRenderer(out io.Writer, theme, term, colorTerm string, colors map[int]themeColor) (*screen.Renderer, error) {
	if !validTheme(theme) {
		return nil, fmt.Errorf("unknown theme %q (choose terminal, dark, aurora or light)", theme)
	}
	palette := make(map[int]screen.RGB)
	builtInRGB := terminalPalette(term, colorTerm)
	if theme == "dark" {
		for id, rgb := range builtInRGB {
			palette[id+256] = rgb
		}
	}
	preset := make(map[int]int)
	for role, hex := range themePresets[theme] {
		rgb := screen.RGB{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex)}
		if builtInRGB != nil {
			preset[role] = role + 512
			palette[role+512] = rgb
		} else {
			preset[role] = nearestANSI(rgb) + 1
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
	resolve := func(role int, background bool, defaultText int) int {
		fallback := fallbackRole(role)
		if value, ok := overrides[role]; ok {
			return value
		}
		if value, ok := overrides[fallback]; ok {
			return value
		}
		if value, ok := preset[role]; ok {
			return value
		}
		if value, ok := preset[fallback]; ok {
			return value
		}
		if theme != "dark" {
			if background {
				return 0
			}
			if fg := terminalForeground(fallback); fg != 0 {
				return fg
			}
			return defaultText
		}
		if _, ok := builtInRGB[fallback]; ok {
			return fallback + 256
		}
		return fallback
	}
	// Resolve overrides first, including an explicit "default" (transparent).
	selection := resolve(selectionBG, true, 0)
	_, customSelection := overrides[selectionBG]
	_, customActive := overrides[active]
	selectionText := 0
	if !customSelection && !customActive && theme != "dark" {
		if bg, ok := preset[runSelectionBG]; ok {
			selection = bg
		} else {
			selection, selectionText = 237, ink // ANSI 236, charcoal
			parts := strings.Split(os.Getenv("COLORFGBG"), ";")
			switch parts[len(parts)-1] {
			case "7", "15", "231", "255":
				selection, selectionText = 254, chrome // ANSI 253, pale gray
			}
		}
	}
	// Apply selection colors only to text. Status markers retain their CI colors.
	selectedRoles := map[int]int{}
	if _, ok := overrides[selectionFG]; ok {
		selectedRoles[ink], selectedRoles[link] = selectionFG, selectionFG
	}
	if _, ok := overrides[selectionBranch]; ok {
		selectedRoles[branchFG] = selectionBranch
	}
	mapStyle := func(s screen.Style) screen.Style {
		if s.BG == selectionBG || s.BG == runSelectionBG {
			if role, ok := selectedRoles[s.FG]; ok {
				s.FG = role
			}
		}
		if s.BG == runSelectionBG {
			s.FG = resolve(s.FG, false, selectionText)
			s.BG = selection
		} else {
			s.FG = resolve(s.FG, false, 0)
			s.BG = resolve(s.BG, true, 0)
		}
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
	case tabKeyFG, branchFG, selectionMarker, keyHintFG:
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
