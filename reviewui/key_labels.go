package reviewui

import "strings"

// Translate only key tokens, never prose, command names or data from GitHub.
func (s scopeKeys) label(token string) string {
	if v, ok := s.labels[token]; ok {
		return v
	}
	return token
}

func (s scopeKeys) hints(text string) string {
	if len(s.labels) == 0 {
		return text
	}
	words := strings.Split(text, " ")
	for i, word := range words {
		// "Space l" is a fixed chord, not the PR open key.
		if i > 0 && words[i-1] == "Space" && len(word) == 1 && keymap.byPrefix[' '][rune(word[0])] != 0 {
			continue
		}
		switch word {
		case "jk", "hjkl", "nN":
			var b strings.Builder
			for _, r := range word {
				b.WriteString(s.label(string(r)))
			}
			words[i] = b.String()
		case "gt/gT", "gg/G", "n/N", "h/l":
			left, right, _ := strings.Cut(word, "/")
			words[i] = s.label(left) + "/" + s.label(right)
		default:
			words[i] = s.label(word)
		}
	}
	return strings.Join(words, " ")
}

// In help, a spaced slash separates shortcuts. A standalone slash is Find.
func (s scopeKeys) help(text string) string {
	if len(s.labels) == 0 {
		return text
	}
	parts := strings.Split(text, " / ")
	for i := range parts {
		parts[i] = s.hints(parts[i])
	}
	return strings.Join(parts, " / ")
}

func (a *app) paletteShortcut(action rune) string {
	if a.bind.vim && !a.runs.open && action >= '1' && action <= '4' {
		return string(action) + a.bind.prs.label("gt")
	}
	if action == '\t' {
		return "Tab"
	}
	if action < 0 && action != previousError && action != nextError && keymap.byAction[action].key == 0 {
		return ""
	}
	return a.scopeKeys().label(originalStroke(action).String())
}

func (a *app) retryHint() string {
	return a.scopeKeys().label("r") + a.tr(" 再試行", " Retry")
}

func (a *app) selectRunHint() message {
	return hint(a.paletteShortcut('4'), "で実行を選び直す", "Select a run")
}

func (a *app) keyboardHelp() []helpGroup {
	groups := helpGroups
	if a.runs.open {
		groups = actionsHelp
	} else if a.jobLog != nil && a.jobLog.repository {
		groups = actionsLogHelp
	}
	editing := helpGroup{message{"検索入力", "Search input"}, []helpBinding{
		{"↑ / ↓", message{"検索履歴を呼び出す", "Recall search history"}},
		{"Ctrl+A / E", message{"先頭 / 末尾", "Start / end of input"}},
		{"Ctrl+U / W / H", message{"左側を削除 / 前の単語 / 1文字", "Delete to start / word / character"}},
		{":noh", message{"検索を解除", "Clear search"}},
	}}
	if a.bind.vim {
		k := a.scopeKeys()
		counts := "5" + k.label("j") + " · 10" + k.label("k") + " · 20" + k.label("G")
		editing.bindings = append(editing.bindings, helpBinding{counts, message{"行数を指定して移動", "Move by count or jump to a row"}})
	}
	return append(groups[:len(groups):len(groups)], editing)
}
