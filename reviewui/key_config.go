package reviewui

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/anton-fuji/ghatop/internal/term"
)

type keySettings struct {
	Preset             string
	Actions, Logs, PRs map[string]string
}
type keyReference struct {
	File     string
	Settings keySettings `yaml:",inline"`
}
type stroke struct{ prefix, key rune }
type scopeKeys struct {
	click  map[string]rune
	keys   map[stroke]rune
	labels map[string]string
}
type userKeys struct {
	vim                bool
	actions, logs, prs scopeKeys
}

const (
	previousError rune = -200 - iota
	nextError
)

// Bind navigation and reading actions only. Confirmations, command execution,
// external applications and notification delivery retain their original keys.
var commonNames = map[string]rune{
	"up": 'k', "down": 'j', "refresh": 'r', "find": '/', "first": term.Home, "last": term.End, "back": 'h',
}
var actionsNames = map[string]rune{"open": 'l', "manage": 'a'}
var logsNames = map[string]rune{"previous_error": previousError, "next_error": nextError, "previous_match": 'N', "next_match": 'n', "zoom": 'z'}
var prsNames = map[string]rune{"open": 'l', "filter": 'f', "title": 'K', "zoom": 'z', "graph": toggleGraph, "history": toggleHistory, "radar": toggleRadar, "replay": toggleReplay, "next_tab": nextPageTab, "previous_tab": previousPageTab, "previous_match": 'N', "next_match": 'n'}

func originalStroke(action rune) stroke {
	switch action {
	case previousError:
		return stroke{'[', 'e'}
	case nextError:
		return stroke{']', 'e'}
	}
	b, ok := keymap.byAction[action]
	if !ok {
		return stroke{0, action}
	}
	return stroke{b.prefix, b.key}
}
func (s stroke) String() string {
	if s.prefix == ' ' {
		return "Space+" + string(s.key)
	}
	return keyName(s.prefix) + keyName(s.key)
}

func parseStroke(value string) (stroke, error) {
	if value == "[e" || value == "]e" {
		return stroke{rune(value[0]), 'e'}, nil
	}
	var prefix rune
	key := value
	if strings.HasPrefix(value, "Space+") {
		prefix = ' '
		key = value[6:]
	} else if strings.HasPrefix(value, "g") && len(value) > 1 {
		prefix = 'g'
		key = value[1:]
	}
	r, n := utf8.DecodeRuneInString(key)
	if n != len(key) || r < '!' || r > '~' || r == '?' || prefix == 0 && strings.ContainsRune("0123456789g:q[]{}oys", r) {
		return stroke{}, fmt.Errorf("invalid or reserved key %q", value)
	}
	if prefix != 0 {
		if action, ok := keymap.byPrefix[prefix][r]; ok && (action == sendCI || action == jumpFile || action == compareLogs || action == toggleSync || action == toggleLanguage) {
			return stroke{}, fmt.Errorf("reserved shortcut %q", value)
		}
	}
	return stroke{prefix, r}, nil
}

func compileKeys(settings map[string]string, extra map[string]rune) (scopeKeys, error) {
	var result scopeKeys
	if len(settings) == 0 {
		return result, nil
	}
	names := maps.Clone(commonNames)
	maps.Copy(names, extra)
	result.keys = make(map[stroke]rune)
	result.labels = make(map[string]string)
	for name := range settings {
		if _, ok := names[name]; !ok {
			return scopeKeys{}, fmt.Errorf("unknown action %q", name)
		}
	}
	used := map[stroke]string{}
	for name, action := range names {
		old := originalStroke(action)
		key := old
		if value, ok := settings[name]; ok {
			var err error
			key, err = parseStroke(value)
			if err != nil {
				return scopeKeys{}, fmt.Errorf("%s: %w", name, err)
			}
			if key != old {
				if key.prefix == '[' || key.prefix == ']' {
					return scopeKeys{}, fmt.Errorf("reserved shortcut %q", value)
				}
				result.labels[old.String()] = key.String()
			}
		}
		if other, ok := used[key]; ok {
			return scopeKeys{}, fmt.Errorf("%s and %s both use %s", other, name, key)
		}
		used[key] = name
	}
	for key, name := range used {
		action := names[name]
		old := originalStroke(action)
		if old == key {
			continue
		}
		if _, taken := used[old]; !taken {
			result.keys[old] = 0
		}
		result.keys[key] = action
	}
	result.click = maps.Clone(keymap.footer)
	for old := range result.labels {
		delete(result.click, old)
	}
	for old, newKey := range result.labels {
		if action, ok := keymap.footer[old]; ok {
			result.click[newKey] = action
		}
	}
	return result, nil
}

func (f *themeFiles) loadKeys(path string, ref keyReference) (userKeys, error) {
	var base keySettings
	if ref.File != "" {
		file := ref.File
		if !filepath.IsAbs(file) {
			file = filepath.Join(filepath.Dir(path), file)
		}
		f.keys = snapshotThemeFile(file)
		in, err := os.Open(file)
		if err != nil {
			return userKeys{}, err
		}
		defer in.Close()
		if err := decodeSingleYAML(in, &base); err != nil {
			return userKeys{}, fmt.Errorf("%s: %w", file, err)
		}
	}
	inline := ref.Settings
	if inline.Preset != "" {
		base.Preset = inline.Preset
	}
	if base.Preset != "" && base.Preset != "default" && base.Preset != "vim" {
		return userKeys{}, fmt.Errorf("preset must be default or vim")
	}
	keys := userKeys{vim: base.Preset == "vim"}
	for _, group := range []struct {
		name       string
		base, over map[string]string
		names      map[string]rune
		out        *scopeKeys
	}{
		{"actions", base.Actions, inline.Actions, actionsNames, &keys.actions},
		{"logs", base.Logs, inline.Logs, logsNames, &keys.logs},
		{"prs", base.PRs, inline.PRs, prsNames, &keys.prs},
	} {
		merged := map[string]string{}
		maps.Copy(merged, group.base)
		maps.Copy(merged, group.over)
		k, err := compileKeys(merged, group.names)
		if err != nil {
			return userKeys{}, fmt.Errorf("%s: %w", group.name, err)
		}
		*group.out = k
	}
	return keys, nil
}

func (a *app) scopeKeys() scopeKeys {
	if a.runs.open {
		return a.bind.actions
	}
	if a.jobLog != nil {
		return a.bind.logs
	}
	return a.bind.prs
}
