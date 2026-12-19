package reviewui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

// Counts are resolved in one movement, never by replaying arbitrary input.
func (a *app) countedMove(action rune, n int) {
	if action == nextPageTab && !a.runs.open && a.jobLog == nil && n <= 4 {
		a.openTab(pageTab(n - 1))
		return
	}
	absolute := action == term.End || action == term.Home
	switch action {
	case previousError, nextError:
		if a.jobLog != nil {
			a.jumpError(action == previousError, n)
		}
		return
	case term.End, term.Home:
		n--
	case 'j', term.Down:
	case 'k', term.Up:
		n = -n
	default:
		return
	}
	switch {
	case a.runs.open:
		if absolute && len(a.runs.Rows) > 0 {
			a.runs.Select(min(n, len(a.runs.Rows)-1))
		} else {
			a.runs.Move(n)
		}
	case a.jobLog != nil:
		v := a.jobLog
		if absolute {
			// G addresses the numbered log line, including when long lines wrap.
			n = max(0, n-a.pages[v.key()].log.OmittedBefore)
			v.MoveTo(v.RowAt(n))
		} else {
			v.MoveTo(v.Top + n)
		}
	case a.detailFocus:
		if absolute {
			*a.detailOffset() = n
		} else {
			a.scrollDetail(n)
		}
	default:
		if absolute {
			a.moveSelection(-1<<30, false)
		}
		a.moveSelection(n, false)
	}
}

func (a *app) normalKey(key rune) rune {
	if a.pointerInput {
		return key
	}
	prefix := a.prefix
	a.prefix = 0
	plain := !a.helpOpen && !a.titleOpen && a.panel.kind == 0 && !a.quota.open
	if key == 27 && (prefix != 0 || a.count != 0) {
		a.count = 0
		return 0
	}
	if key == '?' {
		a.count = 0
		return key
	}
	if prefix == 0 && plain && a.bind.vim && key >= '0' && key <= '9' {
		a.count = min(999999, a.count*10+int(key-'0'))
		return 0
	}
	if prefix == 0 && key != 0 && keymap.byPrefix[key] != nil {
		a.prefix = key
		return 0
	}
	action := key
	if mapped, ok := keymap.byPrefix[prefix][key]; ok || prefix != 0 {
		action = mapped
	}
	if plain {
		if mapped, ok := a.scopeKeys().keys[stroke{prefix, key}]; ok {
			action = mapped
		}
	}
	if n := a.count; n != 0 {
		a.count = 0
		a.countedMove(action, n)
		return 0
	}
	return action
}

func (a *app) drawPending(c *screen.Canvas) {
	if a.prefix == 0 && a.count == 0 {
		return
	}
	if a.helpOpen || a.titleOpen || a.panel.kind != 0 || a.quota.open {
		return
	}
	w, h := c.Size()
	if a.prefix == 0 {
		label := fmt.Sprintf(" %d · %s ", a.count, a.scopeKeys().hints("jk G gg"))
		c.Text(max(0, w-screen.TextWidth(label)-1), h-1, w, label, style(keyHintFG, selectionBG, true))
		return
	}
	type item struct {
		key   rune
		label string
	}
	var rows []item
	add := func(k rune, label string) { rows = append(rows, item{k, label}) }
	if a.prefix == 23 {
		add('h', a.tr("戻る", "Back"))
		if a.jobLog == nil {
			add('l', a.tr("詳細", "Open"))
			add('w', a.tr("切替", "Switch"))
		}
	} else {
		keys := a.scopeKeys()
		actions := mapsForPrefix(a.prefix, keys)
		for k, action := range actions {
			if action == 0 || a.count > 0 && action != term.Home && action != nextPageTab {
				continue
			}
			b := keymap.byAction[action]
			desc := b.description.text(a.View.Locale)
			switch action {
			case term.Home:
				desc = a.tr("先頭", "First row")
			case nextPageTab, previousPageTab, toggleGraph, toggleHistory, toggleRadar, toggleReplay:
				if a.jobLog != nil || a.runs.open {
					continue
				}
				if action == nextPageTab {
					desc = a.tr("次のタブ", "Next tab")
				}
				if action == previousPageTab {
					desc = a.tr("前のタブ", "Previous tab")
				}
			case compareLogs, jumpFile:
				if a.jobLog == nil || a.jobLog.repository || action == jumpFile && a.jobLog.original != nil {
					continue
				}
			case sendCI:
				if a.runs.open || a.jobLog != nil && a.jobLog.repository && !a.canSendRunLog() {
					continue
				}
			case 'r':
				desc = a.tr("更新", "Refresh")
			case '/':
				desc = a.tr("検索", "Find")
			case 'h':
				desc = a.tr("戻る", "Back")
			case 'l':
				desc = a.tr("開く", "Open")
			case 'j':
				desc = "↓"
			case 'k':
				desc = "↑"
			case 'a':
				desc = a.tr("操作", "Manage")
			case 'n':
				desc = a.tr("次の一致", "Next match")
			case 'N':
				desc = a.tr("前の一致", "Previous match")
			case previousError:
				desc = a.tr("前のエラー", "Previous error")
			case nextError:
				desc = a.tr("次のエラー", "Next error")
			case term.End:
				desc = a.tr("末尾", "Last row")
			}
			if desc != "" {
				add(k, desc)
			}
		}
	}
	if len(rows) == 0 {
		c.Text(1, h-1, w-2, a.tr("Esc で解除", "Esc Cancel"), style(keyHintFG, selectionBG, true))
		return
	}
	slices.SortFunc(rows, func(x, y item) int { return int(x.key - y.key) })
	title := keyName(a.prefix)
	if a.prefix == 23 {
		title = "Ctrl+W"
	}
	if a.count > 0 {
		title = fmt.Sprint(a.count) + title
	}
	width := min(44, w-2)
	height := min(len(rows)+2, h-2)
	x, y := w-width-1, h-height-1
	drawPopupFrame(c, x, y, width, height, title, "")
	c.Text(x+width-6, y, 5, " Esc ", style(muted, popupBG, false))
	for i, row := range rows[:height-2] {
		c.Text(x+2, y+i+1, 1, string(row.key), style(keyHintFG, popupBG, true))
		c.Text(x+5, y+i+1, width-6, strings.TrimSpace(row.label), style(ink, popupBG, false))
	}
}

func mapsForPrefix(prefix rune, keys scopeKeys) map[rune]rune {
	out := map[rune]rune{}
	for k, v := range keymap.byPrefix[prefix] {
		out[k] = v
	}
	for k, v := range keys.keys {
		if k.prefix == prefix {
			out[k.key] = v
		}
	}
	return out
}
