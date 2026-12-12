package reviewui

import (
	"context"
	"slices"
	"strings"
	"unicode"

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
	toggleReplay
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
		case 'r':
			return toggleReplay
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

// handleKey reports whether the key requested that the application exit.
func (a *app) handleKey(ctx context.Context, key rune, refresh func(bool), edit func(string), delivered chan<- deliveryResult) bool {
	if a.prompt == commandPrompt {
		var run bool
		key, run = a.commandKey(key)
		if !run {
			return false
		}
	} else if a.prompt != noPrompt {
		mode := a.prompt
		request := a.promptKey(key)
		if key != '\r' && key != '\n' {
			return false
		}
		switch mode {
		case searchPrompt:
			a.query = strings.ToLower(request)
			a.tab, a.detailFocus = overviewTab, false
			a.reconcile()
			return false
		case logSearchPrompt:
			a.searchJobLog(request)
			return false
		case editPrompt:
			if request != "" {
				edit(request)
			}
			return false
		}
	} else {
		if a.inReplay() && a.prefix == 0 && key == ' ' {
			a.replayInput(key)
			return false
		}
		key = a.normalKey(key)
		if a.inReplay() && a.replayInput(key) {
			return false
		}
	}
	if key == '?' {
		a.helpOpen, a.helpTop = !a.helpOpen, 0
		return false
	}
	if a.helpOpen {
		switch key {
		case 27, 'q':
			a.helpOpen = false
		case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
			a.helpTop = max(0, a.helpTop+scrollOffset(key, helpPageSize(a.height)))
		}
		return false
	}
	if a.titleOpen {
		switch key {
		case 'K', 'h', 27, '\r', '\n':
			a.titleOpen = false
			if !a.detailFocus {
				a.reconcile()
			}
		case 'q':
			return true
		case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
			page := max(1, a.height-6)
			a.titleTop = max(0, a.titleTop+scrollOffset(key, page))
		}
		return false
	}
	if a.jobLog != nil {
		switch key {
		case 'q':
			return true
		case sendCI:
			a.manualCI(ctx, delivered)
		case toggleLanguage:
			a.toggleLocale()
		default:
			a.handleJobLogKey(key)
		}
		return false
	}

	switch key {
	case 'q':
		return true
	case 'K':
		if a.selected != 0 {
			a.titleOpen, a.titleTop = true, 0
		}
	case sendCI:
		a.manualCI(ctx, delivered)
	case openEditor:
		if !a.editing {
			a.openPrompt(editPrompt, "")
		}
	case '/', 's':
		a.openPrompt(searchPrompt, "")
	case ':', 16: // Ctrl+P
		a.openPrompt(commandPrompt, "")
	case clearSearch:
		a.query = ""
		a.reconcile()
	case 'n', 'N':
		if a.query != "" {
			offset := 1
			if key == 'N' {
				offset = -1
			}
			a.moveSelection(offset, true)
		}
	case 'r':
		refresh(false)
	case '1', '2', '3', '4':
		a.openTab(pageTab(key - '1'))
	case nextPageTab:
		a.openTab((a.tab + 1) % 4)
	case previousPageTab:
		a.openTab((a.tab + 3) % 4)
	case toggleReplay:
		if a.tab == checksTab && a.checkView == replayPane {
			a.showChecks(summaryPane)
		} else {
			a.showChecks(replayPane)
		}
	case toggleGraph:
		if a.tab == checksTab && a.checkView == graphPane {
			a.showChecks(summaryPane)
		} else {
			a.showChecks(graphPane)
		}
	case toggleBooth:
		if a.tab == checksTab && a.checkView == boothPane {
			a.showChecks(a.boothReturn)
		} else {
			a.boothReturn = summaryPane
			if a.tab == checksTab {
				a.boothReturn = a.checkView
			}
			a.showChecks(boothPane)
		}
	case '[', ']':
		if a.tab == checksTab {
			a.cycleWorkflow(key)
		} else if a.tab == filesTab {
			a.cycleFile(key)
		}
	case '{', '}':
		if a.canOpenJobLog() {
			a.moveCheckJob(key)
		}
	case toggleLanguage:
		a.toggleLocale()
	case 'f':
		order := []review.Filter{review.Failing, review.All, review.Pending, review.Passing}
		a.query = ""
		a.View.Filter = order[(slices.Index(order, a.View.Filter)+1)%len(order)]
		a.reconcile()
	case 19, writeAndQuit: // Ctrl+S and :write.
		if a.saveView() && key == writeAndQuit {
			return true
		}
	case '\t':
		if a.detailFocus {
			a.focusList()
		} else {
			a.detailFocus = true
		}
	case '\r', '\n':
		if a.canOpenJobLog() {
			a.openJobLog()
		} else {
			a.detailFocus = true
		}
	case 'l', term.Right:
		a.detailFocus = true
	case 27:
		if a.tab == checksTab && a.detailFocus && a.checkView != summaryPane {
			a.showChecks(summaryPane)
			return false
		}
		if !a.detailFocus && a.query != "" {
			a.query = ""
			a.reconcile()
		}
		a.focusList()
	case 'h', term.Left:
		a.focusList()
	case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
		a.move(key)
	}
	return false
}

func (a *app) promptKey(key rune) string {
	switch key {
	case 27:
		a.prompt = noPrompt
	case '\r', '\n':
		a.prompt = noPrompt
		return strings.TrimSpace(string(a.input))
	case term.Left:
		a.cursor = max(0, a.cursor-1)
	case term.Right:
		a.cursor = min(len(a.input), a.cursor+1)
	case term.Home:
		a.cursor = 0
	case term.End:
		a.cursor = len(a.input)
	case 8, 127:
		if a.cursor > 0 {
			a.input = slices.Delete(a.input, a.cursor-1, a.cursor)
			a.cursor--
		}
	case term.Delete:
		if a.cursor < len(a.input) {
			a.input = slices.Delete(a.input, a.cursor, a.cursor+1)
		}
	default:
		if len(a.input) < 500 && unicode.IsPrint(key) {
			a.input = slices.Insert(a.input, a.cursor, key)
			a.cursor++
		}
	}
	return ""
}
