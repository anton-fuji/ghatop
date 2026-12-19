package reviewui

import (
	"slices"
	"strings"
	"unicode"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

// Cursor positions and the input limit are measured in runes, including for paste.
func editLine(line *[]rune, cursor *int, key rune, limit int) {
	text := *line
	i := min(*cursor, len(text))
	switch key {
	case term.Left:
		i = max(0, i-1)
	case term.Right:
		i = min(len(text), i+1)
	case term.Home, 1:
		i = 0
	case term.End, 5:
		i = len(text)
	case 8, 127:
		if i > 0 {
			text = slices.Delete(text, i-1, i)
			i--
		}
	case term.Delete:
		if i < len(text) {
			text = slices.Delete(text, i, i+1)
		}
	case 21, 23:
		start := 0
		if key == 23 {
			start = i
			for start > 0 && unicode.IsSpace(text[start-1]) {
				start--
			}
			for start > 0 && !unicode.IsSpace(text[start-1]) {
				start--
			}
		}
		text = slices.Delete(text, start, i)
		i = start
	default:
		if len(text) < limit && unicode.IsPrint(key) {
			text = slices.Insert(text, i, key)
			i++
		}
	}
	*line, *cursor = text, i
}

type searchHistory struct {
	entries []string
	draft   string
	offset  int
}

func (h *searchHistory) save(value string) {
	h.offset = 0
	if strings.TrimSpace(value) == "" || len(h.entries) > 0 && h.entries[len(h.entries)-1] == value {
		return
	}
	if len(h.entries) == 50 {
		h.entries = slices.Delete(h.entries, 0, 1)
	}
	h.entries = append(h.entries, value)
}

// Down past the most recent match restores the unfinished query.
func (h *searchHistory) recall(key rune, text string) (string, bool) {
	if key != term.Up && key != term.Down {
		return "", false
	}
	if h.offset == 0 {
		h.draft = text
	}
	if key == term.Up {
		h.offset = min(len(h.entries), h.offset+1)
	} else {
		h.offset = max(0, h.offset-1)
	}
	if h.offset == 0 {
		return h.draft, true
	}
	return h.entries[len(h.entries)-h.offset], true
}

func (a *app) searchHistory() *searchHistory {
	switch {
	case a.helpOpen:
		return &a.history.help
	case a.runs.open:
		if a.runs.Parent() != nil {
			return &a.history.jobs
		}
		return &a.history.runs
	case a.jobLog != nil:
		return &a.history.log
	case a.localPrompt && a.localSearchEnabled():
		return &a.history.detail[a.tab]
	default:
		return &a.history.prs
	}
}

type searchHistories struct {
	help, runs, jobs, log, prs searchHistory
	detail                     [4]searchHistory
}

func lineDisplay(text []rune, cursor, width int, marker string) string {
	cursor = min(cursor, len(text))
	start, used := cursor, 1
	for start > 0 {
		next := screen.DefaultWidth(string(text[start-1]))
		if used+next > width {
			break
		}
		start--
		used += next
	}
	suffix := cursor
	for suffix < len(text) {
		next := screen.DefaultWidth(string(text[suffix]))
		if used+next > width {
			break
		}
		suffix++
		used += next
	}
	return string(text[start:cursor]) + marker + string(text[cursor:suffix])
}
