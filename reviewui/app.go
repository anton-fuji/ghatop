package reviewui

import (
	"context"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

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
			if a.handleKey(ctx, key, refresh, edit, delivered) {
				return nil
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
