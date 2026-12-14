package reviewui

import (
	"strings"
	"unicode"

	"github.com/anton-fuji/ghatop/screen"
)

type helpSearchState struct {
	active, editing bool
	query           []rune
	previousTop     int
}

func (b helpBinding) matches(query string) bool {
	if query == "" {
		return true
	}
	keys := strings.ToLower(b.keys)
	return strings.Contains(keys, query) ||
		strings.Contains(strings.ReplaceAll(keys, "space ", "space+"), query) ||
		strings.Contains(strings.ToLower(b.description.ja), query) ||
		strings.Contains(strings.ToLower(b.description.en), query)
}

// Consume raw text before normalKey can interpret g or Space as prefixes.
func (a *app) handleHelpSearch(key rune) bool {
	s := &a.helpSearch
	switch {
	case s.active && key == 27:
		a.prefix, a.helpTop = 0, s.previousTop
		*s = helpSearchState{}
	case !s.editing && key == '/':
		if !s.active {
			*s = helpSearchState{active: true, previousTop: a.helpTop}
			a.helpTop = 0
		}
		s.editing, a.prefix = true, 0
	case !s.editing:
		if key == '?' || key == 'q' {
			*s = helpSearchState{}
		}
		return false
	case key == '\r' || key == '\n':
		s.editing = false
	case key == 127 || key == 8:
		if len(s.query) > 0 {
			s.query = s.query[:len(s.query)-1]
			a.helpTop = 0
		}
	case key == 21: // Ctrl+U
		s.query, a.helpTop = nil, 0
	case unicode.IsPrint(key):
		if len(s.query) < 500 {
			s.query = append(s.query, key)
			a.helpTop = 0
		}
	default:
		a.handleHelpKey(key)
	}
	return true
}

func (s helpSearchState) title(width int) string {
	cursor := ""
	if s.editing {
		cursor = "▏"
	}
	return " /" + screen.TailText(string(s.query), width-3-screen.TextWidth(cursor)) + cursor + " "
}

func (a *app) helpHint(width int) string {
	if a.helpSearch.active {
		if a.helpSearch.editing {
			if width < 34 {
				return "↑↓  Enter  Esc"
			}
			return a.tr("↑↓ 移動  Enter 確定  Esc 解除", "↑↓ Scroll  Enter Apply  Esc Clear")
		}
		return a.tr("jk /編集 Esc 解除", "jk /Edit Esc Clear")
	}
	hint := a.tr("jk 移動  gg/G 先頭/末尾  / 検索  Esc / ? 閉じる", "jk Scroll  gg/G Ends  / Search  Esc / ? Close")
	if screen.TextWidth(hint) > width {
		hint = a.tr("jk gg/G /検索 Esc/? 閉じる", "jk gg/G /Find Esc/? Close")
	}
	if screen.TextWidth(hint) > width {
		hint = "jk gg/G / Esc/?"
	}
	return hint
}
