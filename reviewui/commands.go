package reviewui

import (
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

func (c binding) matchesExactly(query string) bool {
	if c.action == toggleSync {
		// Arguments belong to :sync only after the command name is complete.
		query, _, _ = strings.Cut(query, " ")
	}
	return c.name == query || slices.Contains(c.aliases, query)
}

func commandQuery(input []rune) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(input)), ":"))
}

func (a *app) paletteMatches(query string) []binding {
	if a.runs.open {
		commands := []binding{
			{name: "find", action: '/', description: message{"実行・ジョブを検索", "Filter runs or jobs"}},
			{name: "manage", action: 'a', explicit: true, description: message{"Actions 操作", "Manage Actions"}},
			{name: "prs", action: '\t', description: message{"PR 一覧に切り替え", "Switch to pull requests"}},
			{name: "refresh", action: 'r', description: message{"一覧を再取得", "Refresh this list"}},
			{name: "noh", aliases: []string{"nohlsearch"}, action: clearSearch, description: message{"検索を解除", "Clear filter"}},
		}
		for _, key := range []rune{showRuns, 'o', 'y', showAPI, showTimeline, toggleSync, toggleLanguage, '?', 'q'} {
			commands = append(commands, keymap.byAction[key])
		}
		return matchCommands(commands, query, a.View.Locale)
	}
	if a.jobLog == nil {
		if a.localSearchEnabled() {
			commands := slices.Clone(keymap.commands)
			for i, c := range commands {
				switch c.action {
				case '/':
					label := a.localSearchCaption()
					commands[i].description = message{label, label}
				case clearSearch:
					commands[i].description = message{"本文検索を解除", "Clear search in view"}
				}
			}
			return matchCommands(commands, query, a.View.Locale)
		}
		return commandMatches(query, a.View.Locale)
	}
	// Only offer commands that can run without leaving the displayed job.
	var commands []binding
	for _, key := range []rune{'/', clearSearch, compareLogs, jumpFile, showContext, showTimeline, showAPI, sendCI, 'z', 'r', 'o', 'y', toggleSync, toggleLanguage, '?', 'q'} {
		if a.jobLog.repository && (key == jumpFile || key == compareLogs || (key == sendCI && !a.canSendRunLog())) {
			continue
		}
		if key == jumpFile && a.jobLog.original != nil {
			continue
		}
		command := keymap.byAction[key]
		switch key {
		case clearSearch:
			command.description = message{"ログ検索を解除", "Clear log search"}
		case '/':
			command.description = message{"ログを検索", "Find in log"}
		case 'r':
			command.description = message{"ログを再取得", "Reload log"}
		}
		commands = append(commands, command)
	}
	commands = append(commands, binding{name: "next-error", action: nextError, description: message{"次のエラー", "Next error"}}, binding{name: "previous-error", action: previousError, description: message{"前のエラー", "Previous error"}})
	return matchCommands(commands, query, a.View.Locale)
}

func commandMatches(query, locale string) []binding {
	return matchCommands(keymap.commands, query, locale)
}

func matchCommands(commands []binding, query, locale string) []binding {
	query = strings.ToLower(query)
	if query == "" {
		return commands
	}
	var exact, prefix, related []binding
	for _, c := range commands {
		switch {
		case c.matchesExactly(query):
			exact = append(exact, c)
		case strings.HasPrefix(c.name, query) || slices.ContainsFunc(c.aliases, func(alias string) bool {
			return strings.HasPrefix(alias, query)
		}):
			prefix = append(prefix, c)
		case strings.Contains(c.name, query) || strings.Contains(strings.ToLower(c.description.text(locale)), query):
			related = append(related, c)
		}
	}
	return append(append(exact, prefix...), related...)
}

// Argument-bearing commands are handled here before dispatching ordinary
// actions to the current view. Space+s always toggles, regardless of input.
func (a *app) dispatchCommand(key rune) (rune, bool) {
	action, execute := a.commandKey(key)
	if execute && action == toggleSync {
		_, arg, _ := strings.Cut(commandQuery(a.input), " ")
		a.setSync(strings.TrimSpace(arg))
		return 0, false
	}
	return action, execute
}

func (a *app) commandKey(key rune) (rune, bool) {
	query := commandQuery(a.input)
	matches := a.paletteMatches(query)
	a.commandIndex = min(a.commandIndex, max(0, len(matches)-1))
	switch key {
	case term.Up, term.Down, 14, 16:
		if len(matches) > 0 {
			step := 1
			if key == term.Up || key == 16 {
				step = len(matches) - 1
			}
			a.commandIndex = (a.commandIndex + step) % len(matches)
		}
	case '\t', '\r', '\n':
		if len(matches) == 0 {
			return 0, false
		}
		command := matches[a.commandIndex]
		if key == '\t' && command.action == toggleSync && strings.Contains(query, " ") {
			return 0, false // Never discard an interval during completion.
		}
		if key == '\t' || command.explicit && !command.matchesExactly(strings.ToLower(query)) {
			a.openPrompt(commandPrompt, command.name)
			return 0, false
		}
		a.prompt = noPrompt
		return command.action, true
	default:
		old := string(a.input)
		a.promptKey(key)
		if string(a.input) != old {
			a.commandIndex = 0
		}
	}
	return 0, false
}

func (a *app) drawCommandPalette(c *screen.Canvas) {
	w, h := c.Size()
	width := popupWidth(w)
	matches := a.paletteMatches(commandQuery(a.input))
	a.commandIndex = min(a.commandIndex, max(0, len(matches)-1))
	descriptionRows := 0
	if width < 40 && h >= 10 && len(matches) > 0 {
		descriptionRows = 1
	}
	shown := min(max(1, len(matches)), min(9, h-8-descriptionRows))
	height := shown + 4 + descriptionRows
	x, y := a.popupPosition(c, width, height)
	start := min(max(0, a.commandIndex-shown+1), max(0, len(matches)-shown))
	borderTitle := a.tr(" コマンド ", " Command palette ")
	if screen.TextWidth(borderTitle) > width-6 {
		borderTitle = " Cmd "
	}
	drawPopupFrame(c, x, y, width, height, borderTitle, scrollIndicator(start, len(matches), shown))
	c.Text(x+2, y+1, 1, ":", style(link, popupBG, true))
	c.Text(x+4, y+1, width-6, a.promptDisplay(width-6), style(ink, popupBG, true))
	if len(matches) == 0 {
		c.Text(x+2, y+2, width-4, a.tr("一致するコマンドなし", "No matching commands"), style(muted, popupBG, false))
	}
	for i, command := range matches[start:min(len(matches), start+shown)] {
		row := y + 2 + i
		a.mouse.add(x+1, row, width-2, 1, mouseTarget{command: start + i + 1})
		bg, fg := popupBG, ink
		if start+i == a.commandIndex {
			bg, fg = selectionBG, link
			c.Fill(x+1, row, width-2, 1, style(fg, bg, false))
			c.Text(x+2, row, 1, "›", style(selectionMarker, bg, true))
		}
		c.Text(x+4, row, width-6, command.name, style(fg, bg, true))
		if width >= 40 {
			room := width - 21
			if key := a.paletteShortcut(command.action); key != "" && room >= 16+screen.TextWidth(key) {
				size := screen.TextWidth(key)
				c.Text(x+width-2-size, row, size, key, style(keyHintFG, bg, true))
				room -= size + 2
			}
			c.Text(x+19, row, room, command.description.text(a.View.Locale), style(muted, bg, false))
		}
	}
	if descriptionRows > 0 {
		selected := matches[a.commandIndex]
		c.Text(x+2, y+height-3, width-4, selected.description.text(a.View.Locale), style(muted, popupBG, false))
	}
	enter := a.tr("Enter 実行", "Enter Run")
	if len(matches) > 0 && matches[a.commandIndex].explicit &&
		!matches[a.commandIndex].matchesExactly(strings.ToLower(commandQuery(a.input))) {
		enter = a.tr("Enter 補完", "Enter Complete")
	}
	hint := a.tr("↑↓ / Ctrl+N/P  Tab 補完  ", "↑↓ / Ctrl+N/P  Tab Complete  ") + enter + a.tr("  Esc 閉じる", "  Esc Close")
	if screen.TextWidth(hint) > width-2 {
		hint = "↑↓  Tab  " + enter + "  Esc"
	}
	if screen.TextWidth(hint) > width-2 {
		hint = "↑↓ Tab ↵ Esc"
	}
	c.Text(x+1, y+height-2, width-2, hint, style(link, popupBG, false))
}
