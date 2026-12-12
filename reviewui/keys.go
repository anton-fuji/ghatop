package reviewui

import (
	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

type promptMode uint8

const (
	noPrompt promptMode = iota
	editPrompt
	searchPrompt
	commandPrompt
	logSearchPrompt
)

const (
	openEditor rune = -100 - iota
	toggleBooth
	toggleLanguage
	toggleGraph
	nextPageTab
	previousPageTab
	writeAndQuit
	clearSearch
	sendCI
)

func (a *app) normalKey(key rune) rune {
	prefix := a.prefix
	a.prefix = 0
	if key == '?' {
		return key
	}
	switch prefix {
	case 'g':
		switch key {
		case 'g':
			return term.Home
		case 't':
			return nextPageTab
		case 'T':
			return previousPageTab
		case 'w':
			return toggleGraph
		}
		return 0
	case ' ':
		switch key {
		case 'a':
			return openEditor
		case 'b':
			return toggleBooth
		case 'c':
			return sendCI
		case 'l':
			return toggleLanguage
		case 'w':
			return 19
		}
		return 0
	case 23: // Ctrl+W
		switch key {
		case 'h', 'l', term.Left, term.Right:
			return key
		case 'w':
			return '\t'
		}
		return 0
	}
	switch key {
	case 'g', ' ', 23:
		a.prefix = key
		return 0
	case 'G':
		return term.End
	default:
		return key
	}
}

func (a *app) openPrompt(mode promptMode, initial string) {
	a.prompt, a.input = mode, []rune(initial)
	a.cursor = len(a.input)
	if mode == commandPrompt {
		a.commandIndex = 0
	}
}

func (a *app) saveView() bool {
	if err := review.Save(a.Path, a.View); err != nil {
		a.status = message{"保存エラー · " + err.Error(), "Save failed · " + err.Error()}
		return false
	}
	a.status = message{"保存済み · " + a.Path, "Saved · " + a.Path}
	return true
}
