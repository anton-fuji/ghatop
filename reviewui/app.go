package reviewui

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

// Options configures the saved view and optional data sources for an embedded review UI.
type Options struct {
	View       review.View
	Path       string
	AI         string
	Theme      string
	ThemeFile  string
	ConfigPath string
	Agent      string
	WatchCI    time.Duration
	Sources    map[string]review.Source
}

type message struct{ ja, en string }

func (m message) text(locale string) string {
	if locale == "ja" {
		return m.ja
	}
	return m.en
}

type app struct {
	Options
	prs                    []review.PR
	selected               int
	listTop, detailTop     int
	detailFocus            bool
	width, height          int
	prompt                 promptMode
	commandIndex           int
	prefix                 rune
	input                  []rune
	cursor                 int
	editing, loading       bool
	status                 message
	ciStatus               message
	delivery               ciDelivery
	tab                    pageTab
	checkView, boothReturn checkPane
	checksTop, boothTop    int
	workflowIndex          int
	runReplaced            bool
	graphTop               int
	checkChoice            string
	revealCheck            bool
	jobLog                 *jobLogView
	fileIndex, fileTop     int
	talkTop                int
	titleOpen              bool
	titleTop               int
	helpOpen               bool
	helpTop                int
	query                  string
	pages                  map[pageKey]pageData
}

type fetchResult struct {
	prs       []review.PR
	err       error
	automatic bool
}

type editResult struct {
	base, next review.View
	err        error
}

// Run opens an interactive view on the current stdin and stdout.
func Run(ctx context.Context, opts Options) error {
	if opts.Path == "" {
		opts.Path = ".tui/review.json"
	}
	if opts.AI == "" {
		opts.AI = "local"
	}
	colors, err := loadConfiguredTheme(opts.ConfigPath, opts.ThemeFile)
	if err != nil {
		return err
	}
	if opts.Theme == "" {
		opts.Theme = colors.Base
	}
	renderer, err := themeRenderer(os.Stdout, opts.Theme, os.Getenv("TERM"), os.Getenv("COLORTERM"), colors.Colors)
	if err != nil {
		return err
	}
	if err := opts.View.Validate(); err != nil {
		return err
	}
	opts.Agent = strings.TrimSpace(opts.Agent)
	if err := opts.validateCI(); err != nil {
		return err
	}
	source, err := review.ResolveSource(opts.View.Source, opts.Sources)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	terminal, err := term.Open(os.Stdin, os.Stdout)
	if err != nil {
		return err
	}
	defer terminal.Close()
	keys := terminal.Keys(ctx)
	resizes := make(chan os.Signal, 1)
	signal.Notify(resizes, syscall.SIGWINCH)
	defer signal.Stop(resizes)
	a := app{Options: opts, pages: make(map[pageKey]pageData)}
	fetched := make(chan fetchResult, 1)
	edited := make(chan editResult, 1)
	delivered := make(chan deliveryResult, 1)
	var manualTick <-chan time.Time
	if opts.Agent != "" {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		manualTick = ticker.C
	}
	var ciTick <-chan time.Time
	if opts.WatchCI > 0 {
		ticker := time.NewTicker(opts.WatchCI)
		defer ticker.Stop()
		ciTick = ticker.C
		a.ciStatus = message{"CI監視中 · " + opts.Agent, "Watching CI · " + opts.Agent}
	}
	pageUpdates := make(chan pageResult)
	var pending pageKey
	var serial uint64
	var stopPage context.CancelFunc
	cancelPage := func() {
		if stopPage != nil {
			stopPage()
			stopPage = nil
			pending = pageKey{}
			serial++
		}
	}
	defer cancelPage()
	syncPage := func() {
		key, fetch := a.pageRequest()
		_, cached := a.pages[key]
		if fetch == nil || cached {
			cancelPage()
			return
		}
		if pending == key {
			return
		}
		cancelPage()
		requestCtx, stop := context.WithTimeout(ctx, 15*time.Second)
		stopPage, pending = stop, key
		request := serial
		go func() {
			defer stop()
			value := fetch(requestCtx)
			select {
			case pageUpdates <- pageResult{key, request, value}:
			case <-ctx.Done():
			}
		}()
	}
	refresh := func(automatic bool) {
		if a.loading {
			return
		}
		a.loading = true
		view := a.View
		go func() {
			requestCtx, stop := context.WithTimeout(ctx, 25*time.Second)
			defer stop()
			prs, err := source(requestCtx, view)
			fetched <- fetchResult{prs, err, automatic}
		}()
	}
	edit := func(request string) {
		a.editing = true
		view, backend := a.View, a.AI
		target := "list"
		if a.detailFocus {
			target = "detail"
		}
		go func() {
			requestCtx, stop := context.WithTimeout(ctx, 90*time.Second)
			defer stop()
			next, err := review.Edit(requestCtx, backend, request, view, target)
			edited <- editResult{view, next, err}
		}()
	}
	refresh(false)
	for {
		a.width, a.height, err = terminal.Size()
		if err != nil {
			return err
		}
		syncPage()
		if err := renderer.Draw(a.frame()); err != nil {
			return err
		}
		var retryManual <-chan time.Time
		if !a.delivery.inFlight && len(a.delivery.manual) > 0 {
			retryManual = manualTick
		}
		select {
		case <-ctx.Done():
			return nil
		case <-resizes:
		case <-ciTick:
			refresh(true)
		case <-retryManual:
			a.sendManual(ctx, delivered)
		case result := <-delivered:
			a.finishCI(result)
		case result := <-fetched:
			a.loading = false
			if result.err != nil {
				a.status = message{"取得エラー · " + result.err.Error(), "Refresh failed · " + result.err.Error()}
				continue
			}
			run, _, runCount := a.currentWorkflow()
			selected := a.selected
			if result.automatic {
				if a.invalidateChangedPages(result.prs, pending) {
					cancelPage()
				}
			} else {
				clear(a.pages)
				cancelPage()
			}
			a.prs = result.prs
			a.reconcile()
			if runCount > 0 && selected == a.selected {
				a.retainWorkflow(run)
			}
			a.status = message{}
			if opts.WatchCI > 0 {
				failures := a.delivery.newlyFailed(a.prs)
				if len(a.delivery.manual) == 0 {
					a.sendFailures(ctx, failures[:min(len(failures), maxCIReportChecks)], false, delivered)
				}
			}
		case result := <-edited:
			a.applyEdit(result)
		case result := <-pageUpdates:
			if result.serial == serial && result.key == pending {
				a.pages[result.key] = result.data
				cancelPage()
			}
		case key, ok := <-keys:
			if !ok || key == 3 {
				return nil
			}
			if a.prompt == commandPrompt {
				var run bool
				key, run = a.commandKey(key)
				if !run {
					continue
				}
			} else if a.prompt != noPrompt {
				mode := a.prompt
				request := a.promptKey(key)
				if key != '\r' && key != '\n' {
					continue
				}
				switch mode {
				case searchPrompt:
					a.query = strings.ToLower(request)
					a.tab, a.detailFocus = overviewTab, false
					a.reconcile()
					continue
				case logSearchPrompt:
					a.searchJobLog(request)
					continue
				case editPrompt:
					if request != "" {
						edit(request)
					}
					continue
				}
			} else {
				key = a.normalKey(key)
			}
			if key == '?' {
				a.helpOpen, a.helpTop = !a.helpOpen, 0
				continue
			}
			if a.helpOpen {
				switch key {
				case 27, 'q':
					a.helpOpen = false
				case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
					a.helpTop = max(0, a.helpTop+scrollOffset(key, helpPageSize(a.height)))
				}
				continue
			}
			if a.titleOpen {
				switch key {
				case 'K', 'h', 27, '\r', '\n':
					a.titleOpen = false
				case 'q':
					return nil
				case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
					page := max(1, a.height-6)
					a.titleTop = max(0, a.titleTop+scrollOffset(key, page))
				}
				continue
			}
			if a.jobLog != nil {
				switch key {
				case 'q':
					return nil
				case sendCI:
					a.manualCI(ctx, delivered)
				case toggleLanguage:
					a.toggleLocale()
				default:
					a.handleJobLogKey(key)
				}
				continue
			}

			switch key {
			case 'q':
				return nil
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
					return nil
				}
			case '\t':
				a.detailFocus = !a.detailFocus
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
					continue
				}
				if !a.detailFocus && a.query != "" {
					a.query = ""
					a.reconcile()
				}
				a.detailFocus = false
			case 'h', term.Left:
				a.detailFocus = false
			case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
				a.move(key)
			}
		}
	}
}

func (a *app) toggleLocale() {
	if a.View.Locale == "ja" {
		a.View.Locale = "en"
	} else {
		a.View.Locale = "ja"
	}
}

func (a *app) applyEdit(result editResult) {
	a.editing = false
	if result.err != nil {
		a.status = message{"変更エラー · " + result.err.Error(), "Edit failed · " + result.err.Error()}
		return
	}
	changed := false
	if result.base.Filter != result.next.Filter {
		a.View.Filter = result.next.Filter
		a.reconcile()
		changed = true
	}
	if !slices.Equal(result.base.Details, result.next.Details) {
		a.View.Details = result.next.Details
		changed = true
	}
	a.status = message{"一致する変更がありません", "No matching view change"}
	if changed {
		a.status = message{"画面を更新しました", "View updated"}
	}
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

func (a *app) visible() []review.PR {
	var visible []review.PR
	for _, pr := range a.prs {
		if a.query == "" && a.View.Filter != review.All && a.View.Filter != pr.State() {
			continue
		}
		if a.query == "" || strings.Contains(strings.ToLower(fmt.Sprintf("#%d %s @%s", pr.Number, pr.Title, pr.Author)), a.query) {
			visible = append(visible, pr)
		}
	}
	return visible
}

func (a *app) reconcile() {
	prs := a.visible()
	if slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == a.selected }) >= 0 {
		return
	}
	a.selected, a.listTop, a.detailTop = 0, 0, 0
	a.resetPagePositions()
	if len(prs) > 0 {
		a.selected = prs[0].Number
	}
}

func (a *app) move(key rune) {
	page := a.listPage()
	if a.detailFocus {
		page = a.detailPageSize()
	}
	offset := scrollOffset(key, page)
	if a.detailFocus {
		var top *int
		switch a.tab {
		case checksTab:
			switch a.checkView {
			case graphPane:
				top = &a.graphTop
			case boothPane:
				top = &a.boothTop
			default:
				top = &a.checksTop
			}
		case conversationTab:
			top = &a.talkTop
		case filesTab:
			top = &a.fileTop
		default:
			top = &a.detailTop
		}
		*top = max(0, *top+offset)
		return
	}
	a.moveSelection(offset, false)
}

func scrollOffset(key rune, page int) int {
	return map[rune]int{term.Up: -1, term.Down: 1, 'k': -1, 'j': 1, term.PageUp: -page, term.PageDown: page,
		term.Home: -1 << 30, term.End: 1 << 30, 4: max(1, page/2), 21: -max(1, page/2), 6: page, 2: -page}[key]
}

func (a *app) moveSelection(offset int, cycle bool) {
	prs := a.visible()
	if len(prs) == 0 {
		return
	}
	index := slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == a.selected })
	nextIndex := min(len(prs)-1, max(0, index+offset))
	if cycle {
		nextIndex = (index + offset + len(prs)) % len(prs)
	}
	next := prs[nextIndex].Number
	if a.selected != next {
		a.selected, a.detailTop = next, 0
		a.resetPagePositions()
	}
}

func (a *app) tr(ja, en string) string { return (message{ja, en}).text(a.View.Locale) }

func stateLabel(a *app, filter review.Filter) string {
	switch filter {
	case review.Failing:
		return a.tr("失敗", "failed")
	case review.Passing:
		return a.tr("成功", "passed")
	case review.Pending:
		return a.tr("未確定", "pending")
	default:
		return a.tr("すべて", "all")
	}
}

func (a *app) sourceLabel() string {
	if a.View.Source == "demo" {
		return a.tr("ghatop  [デモ]", "ghatop  [Demo]")
	}
	if a.View.Source == "github" {
		return "ghatop / " + a.View.Repo
	}
	return "ghatop / " + a.View.Source
}
