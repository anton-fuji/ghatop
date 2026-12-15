package reviewui

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

type promptMode uint8

const (
	noPrompt promptMode = iota
	searchPrompt
	commandPrompt
	logSearchPrompt
)

func (a *app) openPrompt(mode promptMode, initial string) {
	if mode != commandPrompt {
		a.searchHistory().offset = 0
	}
	a.prompt, a.input = mode, []rune(initial)
	a.cursor = len(a.input)
	if mode == commandPrompt {
		a.commandIndex = 0
	}
}

// handleKey reports whether the key requested that the application exit.
func (a *app) handleKey(ctx context.Context, key rune, refresh func(bool), delivered chan<- deliveryResult) bool {
	if a.panel.kind != 0 {
		a.activityKey(ctx, key)
		return false
	}
	if a.helpOpen && a.handleHelpSearch(key) {
		return false
	}
	if a.runs.open && !a.helpOpen && !a.quota.open {
		return a.runsKey(ctx, key)
	}
	if a.quota.open {
		switch key {
		case 27, 'q':
			a.quota.open = false
		case 'r':
			a.requestQuota(ctx, true)
		}
		return false
	}
	if a.logChord(key) {
		return false
	}
	switch a.prompt {
	case commandPrompt:
		var run bool
		key, run = a.dispatchCommand(key)
		if !run {
			return false
		}
	case noPrompt:
		// In replay, an unprefixed Space controls playback instead of starting a sequence.
		if a.inReplay() && a.prefix == 0 && key == ' ' {
			a.replayInput(key)
			return false
		}
		key = a.normalKey(key)
		if key == 0 {
			return false
		}
		if a.inReplay() && a.replayInput(key) {
			return false
		}
	default:
		a.handlePromptInput(key)
		return false
	}
	switch {
	case key == '?':
		a.helpOpen, a.helpTop = !a.helpOpen, 0
	case a.helpOpen:
		a.handleHelpKey(key)
	case key == showRuns:
		if a.View.Source != "github" {
			a.status = message{"GitHub表示で利用できます", "Use a GitHub view"}
			return false
		}
		a.local = detailSearch{}
		a.runs.open = true
		a.refreshRuns(ctx)
	case key == showTimeline || key == showContext:
		a.panel = activityPanel{kind: key}
		if key == showContext {
			a.panel.snapshot = a.failureSnapshot()
		}
	case key == showAPI:
		a.quota.open = true
		a.requestQuota(ctx, false)
	case key == 'o' || key == 'y':
		a.startLink(ctx, key)
	case a.titleOpen:
		return a.handleTitleKey(key)
	case key == 'z':
		a.toggleZoom()
	case key == ':' || key == 16: // Ctrl+P
		a.openPrompt(commandPrompt, "")
	case key == 'q':
		return true
	case key == sendCI:
		a.manualCI(ctx, delivered)
	case key == toggleSync:
		a.setSync("toggle")
	case key == toggleLanguage:
		a.toggleLocale()
	case key == 'r' && a.poll.limited(time.Now()):
		// Keep a cached job log visible while requests are paused.
		return false
	case key == jumpFile || key == compareLogs:
		if a.jobLog == nil {
			a.status = message{"失敗ログで使用 · 4 → Enter", "Open a log first · 4 → Enter"}
		} else if key == compareLogs {
			a.toggleFailureDiff()
		} else if a.jobLog.original == nil {
			a.jumpSource(ctx)
		} else {
			a.status = message{"Esc でログへ戻って gf", "Esc to log, then gf"}
		}
	case a.jobLog != nil:
		a.handleJobLogKey(key)
	default:
		return a.handleViewKey(key, refresh)
	}
	return false
}

func (a *app) handlePromptInput(key rune) {
	mode := a.prompt
	if text, ok := a.searchHistory().recall(key, string(a.input)); ok {
		a.input = []rune(text)
		a.cursor = len(a.input)
		return
	}
	request := a.promptKey(key)
	if key != '\r' && key != '\n' {
		return
	}
	a.searchHistory().save(request)
	switch mode {
	case searchPrompt:
		if a.localPrompt {
			if a.localSearchEnabled() {
				a.local = detailSearch{query: strings.ToLower(request), index: -1}
				a.status = message{}
			}
			return
		}
		a.local = detailSearch{}
		a.query = strings.ToLower(request)
		a.tab, a.detailFocus = overviewTab, false
		a.reconcile()
	case logSearchPrompt:
		a.searchJobLog(request)
	}
}

func (a *app) handleHelpKey(key rune) {
	if key == 27 || key == 'q' {
		a.helpOpen = false
		return
	}
	a.helpTop = max(0, a.helpTop+scrollOffset(key, helpPageSize(a.height)))
}

func (a *app) handleTitleKey(key rune) bool {
	switch key {
	case 'K', 'h', 27, '\r', '\n':
		a.titleOpen = false
		if !a.detailFocus {
			a.reconcileAfterRefresh()
		}
	case 'q':
		return true
	default:
		a.titleTop = max(0, a.titleTop+scrollOffset(key, max(1, a.height-6)))
	}
	return false
}

func (a *app) handleViewKey(key rune, refresh func(bool)) bool {
	switch key {
	case 'K':
		if a.selected != 0 {
			a.titleOpen, a.titleTop = true, 0
		}
	case '/', 's':
		a.localPrompt = key == '/' && a.localSearchEnabled()
		a.openPrompt(searchPrompt, "")
	case resetView:
		a.resetPreferences()
	case clearSearch:
		if a.localSearchEnabled() {
			a.local = detailSearch{}
			a.status = message{}
			break
		}
		a.query = ""
		a.reconcile()
	case 'n', 'N':
		if a.localSearchEnabled() {
			a.status = message{}
			a.local.step = 1
			if key == 'N' {
				a.local.step = -1
			}
			break
		}
		if a.query != "" {
			offset := 1
			if key == 'N' {
				offset = -1
			}
			a.moveSelection(offset, true)
		}
	case 'r':
		if a.detailFocus && a.tab == checksTab && a.checkView == historyPane && !a.runReplaced {
			a.reloadHistory()
			a.status = message{}
			return false
		}
		if a.detailFocus {
			if key, load := a.pageRequest(); load != nil && a.pages[key].err != nil {
				delete(a.pages, key)
				a.status = message{}
				return false
			}
		}
		refresh(false)
	case 'f':
		order := []review.Filter{review.Failing, review.All, review.Pending, review.Passing}
		a.query = ""
		a.View.Filter = order[(slices.Index(order, a.View.Filter)+1)%len(order)]
		a.reconcile()
	default:
		a.handleNavigation(key)
	}
	return false
}

func (a *app) handleNavigation(key rune) {
	switch key {
	case '1', '2', '3', '4':
		a.openTab(pageTab(key - '1'))
	case nextPageTab:
		a.openTab((a.tab + 1) % 4)
	case previousPageTab:
		a.openTab((a.tab + 3) % 4)
	case toggleHistory, toggleRadar:
		radar := key == toggleRadar
		if a.tab == checksTab && a.checkView == historyPane && a.detailFocus && a.radar == radar {
			a.showChecks(summaryPane)
		} else {
			if a.radar != radar {
				a.historyTop = 0
			}
			a.radar = radar
			a.showChecks(historyPane)
		}
	case toggleReplay:
		a.toggleChecksView(replayPane)
	case toggleGraph:
		a.toggleChecksView(graphPane)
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
	case '\t':
		if a.detailFocus {
			a.focusList()
		} else {
			a.focusDetail()
		}
	case '\r', '\n':
		if a.canOpenJobLog() {
			a.openJobLog()
		} else {
			a.focusDetail()
		}
	case 'l', term.Right:
		a.focusDetail()
	case 27:
		if a.tab == checksTab && a.detailFocus && a.checkView != summaryPane {
			a.showChecks(summaryPane)
			return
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
}

func (a *app) toggleChecksView(pane checkPane) {
	if a.tab == checksTab && a.checkView == pane {
		pane = summaryPane
	}
	a.showChecks(pane)
}

func (a *app) promptKey(key rune) string {
	switch key {
	case 27:
		a.prompt = noPrompt
	case '\r', '\n':
		a.prompt = noPrompt
		return strings.TrimSpace(string(a.input))
	default:
		editLine(&a.input, &a.cursor, key, 500)
	}
	return ""
}
