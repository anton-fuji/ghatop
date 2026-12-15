package reviewui

import "github.com/anton-fuji/ghatop/internal/term"

const (
	toggleLanguage rune = -100 - iota
	toggleGraph
	toggleReplay
	toggleHistory
	toggleRadar
	compareLogs
	jumpFile
	nextPageTab
	previousPageTab
	clearSearch
	sendCI
	resetView
	showAPI
	showRuns
	showTimeline
	showContext
	toggleSync
)

// A binding describes an action across input, the palette, help and footer.
// A positive action is its own key by default. Negative actions with no key
// are palette-only. Keep palette entries in their display order.
type binding struct {
	action      rune
	prefix, key rune
	name        string
	aliases     []string
	description message
	explicit    bool // Require an exact command name or alias before executing.
	clickable   bool // Opt in only for navigation. Writing, sending and quitting stay keyboard-only.
}

var bindings = []binding{
	{name: "find", action: '/', clickable: true, description: message{"PRを検索", "Find a pull request"}},
	{name: "checks", action: '4', description: message{"チェック結果を開く", "Open checks"}},
	{name: "files", aliases: []string{"diff"}, action: '3', description: message{"変更ファイルを開く", "Open the diff"}},
	{name: "graph", action: toggleGraph, clickable: true, prefix: 'g', key: 'w', description: message{"依存関係の図を切り替え", "Toggle the workflow graph"}},
	{name: "replay", action: toggleReplay, clickable: true, prefix: 'g', key: 'r', description: message{"CIの実行を再生", "Replay the CI timeline"}},
	{name: "history", action: toggleHistory, clickable: true, prefix: 'g', key: 'h', description: message{"CIの実行履歴と成功率", "CI history and pass rates"}},
	{name: "radar", action: toggleRadar, clickable: true, prefix: 'g', key: 'a', description: message{"ジョブの不安定さを調べる", "Inspect flaky jobs"}},
	{name: "failure-diff", action: compareLogs, clickable: true, prefix: 'g', key: 'd', description: message{"ログで前回成功時と比較", "Compare job log with previous success"}},
	{name: "source", action: jumpFile, explicit: true, prefix: 'g', key: 'f', description: message{"ログの該当行をエディタで開く", "Open log location in editor"}},
	{name: "ci-send", action: sendCI, prefix: ' ', key: 'c', description: message{"CI失敗をエージェントへ送る", "Send CI failures to the agent"}, explicit: true},
	{name: "open", action: 'o', explicit: true, description: message{"GitHubで開く", "Open in browser"}},
	{name: "copy", aliases: []string{"yank"}, action: 'y', explicit: true, description: message{"URLをコピー", "Copy URL"}},
	{name: "zoom", action: 'z', clickable: true, description: message{"ペインを最大化・元に戻す", "Maximize or restore pane"}},
	{name: "runs", action: showRuns, description: message{"リポジトリのActions実行一覧", "Recent repository Actions runs"}},
	{name: "timeline", action: showTimeline, description: message{"失敗から復旧までの経過", "CI failures, notifications and recovery"}},
	{name: "context", action: showContext, description: message{"失敗情報のJSONを確認", "Inspect failure context as JSON"}},
	{name: "api", action: showAPI, description: message{"GitHub API の残量とリセット時刻", "GitHub API quota and reset times"}},
	{name: "reset", action: resetView, explicit: true, description: message{"絞り込み・検索・ペイン幅を初期化", "Reset filter, search and pane width"}},
	{name: "overview", action: '1', description: message{"PR概要を開く", "Open the PR overview"}},
	{name: "conversation", aliases: []string{"talk"}, action: '2', description: message{"会話を開く", "Open the conversation"}},
	{name: "title", action: 'K', clickable: true, description: message{"PRタイトルを全文表示", "Read the full PR title"}},
	{name: "filter", action: 'f', description: message{"CIフィルターを切り替え", "Cycle the CI filter"}},
	{name: "refresh", action: 'r', clickable: true, description: message{"PRを再取得", "Refresh pull requests"}},
	{name: "noh", aliases: []string{"nohlsearch"}, action: clearSearch, description: message{"PR検索を解除", "Clear the PR search"}},
	{name: "sync", action: toggleSync, prefix: ' ', key: 's', explicit: true, description: message{"自動更新 · auto / off / 10s", "Refresh · auto / off / 10s"}},
	{name: "lang", action: toggleLanguage, prefix: ' ', key: 'l', description: message{"日本語 / 英語の切り替え", "Switch Japanese / English"}},
	{name: "help", aliases: []string{"h"}, action: '?', description: message{"キー操作のヘルプ", "Open keyboard help"}},
	{name: "q", aliases: []string{"quit"}, action: 'q', description: message{"終了", "Quit"}, explicit: true},

	// Non-palette actions, including the keys that can be clicked in the footer.
	{action: term.Home, prefix: 'g', key: 'g'},
	{action: term.End, key: 'G'},
	{action: nextPageTab, prefix: 'g', key: 't'},
	{action: previousPageTab, prefix: 'g', key: 'T'},
	{action: 27, clickable: true},
	{action: '\r', clickable: true},
	{action: ' ', clickable: true},
	{action: 'h', clickable: true},
	{action: '[', clickable: true},
	{action: ']', clickable: true},
	{action: '{', clickable: true},
	{action: '}', clickable: true},
}

func keyName(key rune) string {
	switch key {
	case 0:
		return ""
	case ' ':
		return "Space"
	case '\r':
		return "Enter"
	case 27:
		return "Esc"
	default:
		return string(key)
	}
}

func (b binding) shortcut(spaceSeparator string) string {
	switch b.prefix {
	case ' ':
		return "Space" + spaceSeparator + keyName(b.key)
	case 0:
		return keyName(b.key)
	default:
		return keyName(b.prefix) + keyName(b.key)
	}
}

type bindingIndex struct {
	byAction map[rune]binding
	byPrefix map[rune]map[rune]rune
	footer   map[string]rune
	commands []binding
}

func indexBindings(list []binding) bindingIndex {
	index := bindingIndex{
		byAction: make(map[rune]binding),
		byPrefix: map[rune]map[rune]rune{
			23: {'h': 'h', 'l': 'l', term.Left: term.Left, term.Right: term.Right, 'w': '\t'}, // Ctrl+W
		},
		footer: make(map[string]rune),
	}
	for _, b := range list {
		if b.key == 0 && b.action > 0 {
			b.key = b.action
		}
		index.byAction[b.action] = b
		if b.name != "" {
			index.commands = append(index.commands, b)
		}
		if b.key != 0 {
			if index.byPrefix[b.prefix] == nil {
				index.byPrefix[b.prefix] = make(map[rune]rune)
			}
			index.byPrefix[b.prefix][b.key] = b.action
		}
		if b.clickable && !b.explicit {
			index.footer[b.shortcut("+")] = b.action
		}
	}
	return index
}

var keymap = indexBindings(bindings)

func shortcut(action rune) string    { return keymap.byAction[action].shortcut("+") }
func helpKey(action rune) string     { return keymap.byAction[action].shortcut(" ") }
func commandName(action rune) string { return ":" + keymap.byAction[action].name }

func (a *app) normalKey(key rune) rune {
	prefix := a.prefix
	a.prefix = 0
	if key == '?' {
		return key
	}
	if prefix != 0 {
		return keymap.byPrefix[prefix][key]
	}
	if key != 0 && keymap.byPrefix[key] != nil {
		a.prefix = key
		return 0
	}
	if action, ok := keymap.byPrefix[0][key]; ok {
		return action
	}
	return key
}
