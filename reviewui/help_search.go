package reviewui

import (
	"strings"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

type helpSearchState struct {
	active, editing bool
	query           []rune
	previousTop     int
	cursor          int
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
		s.cursor = len(s.query)
		a.history.help.offset = 0
	case !s.editing:
		if key == '?' || key == 'q' {
			*s = helpSearchState{}
		}
		return false
	case key == '\r' || key == '\n':
		a.history.help.save(string(s.query))
		s.editing = false
	default:
		if len(a.history.help.entries) == 0 && (key == term.Up || key == term.Down) {
			a.handleHelpKey(key)
			return true
		}
		if text, ok := a.history.help.recall(key, string(s.query)); ok {
			s.query = []rune(text)
			s.cursor = len(s.query)
		} else {
			editLine(&s.query, &s.cursor, key, 500)
		}
		a.helpTop = 0
	}
	return true
}

func (s helpSearchState) title(width int) string {
	if s.editing {
		return " /" + lineDisplay(s.query, s.cursor, width-3, "▏") + " "
	}
	return " /" + screen.TailText(string(s.query), width-3) + " "
}

func (a *app) helpHint(width int) string {
	if a.helpSearch.active {
		if a.helpSearch.editing {
			if width < 34 {
				return "↑↓  Enter  Esc"
			}
			return a.tr("↑↓ 履歴  Enter 確定  Esc 解除", "↑↓ History  Enter Apply  Esc Clear")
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
