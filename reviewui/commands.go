package reviewui

import (
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

type command struct {
	name        string
	aliases     []string
	action      rune
	description message
	explicit    bool
}

var commands = []command{
	{name: "find", action: '/', description: message{"PRを検索", "Find a pull request"}},
	{name: "checks", action: '4', description: message{"チェック結果を開く", "Open checks"}},
	{name: "files", aliases: []string{"diff"}, action: '3', description: message{"変更ファイルを開く", "Open the diff"}},
	{name: "graph", action: toggleGraph, description: message{"依存関係の図を切り替え", "Toggle the workflow graph"}},
	{name: "replay", action: toggleReplay, description: message{"CIの実行を再生", "Replay the CI timeline"}},
	{name: "booth", action: toggleBooth, description: message{"CI実況席を切り替え", "Toggle the CI Booth"}},
	{name: "ci-send", action: sendCI, description: message{"CI失敗をエージェントへ送る", "Send CI failures to the agent"}, explicit: true},
	{name: "overview", action: '1', description: message{"PR概要を開く", "Open the PR overview"}},
	{name: "conversation", aliases: []string{"talk"}, action: '2', description: message{"会話を開く", "Open the conversation"}},
	{name: "title", action: 'K', description: message{"PRタイトルを全文表示", "Read the full PR title"}},
	{name: "filter", action: 'f', description: message{"CIフィルターを切り替え", "Cycle the CI filter"}},
	{name: "refresh", action: 'r', description: message{"PRを再取得", "Refresh pull requests"}},
	{name: "noh", aliases: []string{"nohlsearch"}, action: clearSearch, description: message{"PR検索を解除", "Clear the PR search"}},
	{name: "ai", action: openEditor, description: message{"画面の表示項目を編集", "Edit the current view"}},
	{name: "lang", action: toggleLanguage, description: message{"日本語 / 英語の切り替え", "Switch Japanese / English"}},
	{name: "help", aliases: []string{"h"}, action: '?', description: message{"キー操作のヘルプ", "Open keyboard help"}},
	{name: "w", aliases: []string{"write"}, action: 19, description: message{"画面設定を保存", "Save the view"}, explicit: true},
	{name: "q", aliases: []string{"quit"}, action: 'q', description: message{"終了", "Quit"}, explicit: true},
	{name: "wq", aliases: []string{"x"}, action: writeAndQuit, description: message{"保存して終了", "Save and quit"}, explicit: true},
}

func (c command) matchesExactly(query string) bool {
	return c.name == query || slices.Contains(c.aliases, query)
}

func commandQuery(input []rune) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(input)), ":"))
}

func commandMatches(query, locale string) []command {
	query = strings.ToLower(query)
	if query == "" {
		return commands
	}
	var exact, prefix, related []command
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

func (a *app) commandKey(key rune) (rune, bool) {
	query := commandQuery(a.input)
	matches := commandMatches(query, a.View.Locale)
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
	matches := commandMatches(commandQuery(a.input), a.View.Locale)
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
		bg, fg, marker := popupBG, ink, " "
		if start+i == a.commandIndex {
			bg, fg, marker = selectionBG, link, "›"
			c.Fill(x+1, row, width-2, 1, style(fg, bg, false))
		}
		c.Text(x+2, row, 1, marker, style(fg, bg, true))
		c.Text(x+4, row, width-6, command.name, style(fg, bg, true))
		if width >= 40 {
			c.Text(x+19, row, width-21, command.description.text(a.View.Locale), style(muted, bg, false))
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
