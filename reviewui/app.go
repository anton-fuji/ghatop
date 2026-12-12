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
	View            review.View
	Path            string
	AI              string
	Theme           string
	ThemeFile       string
	ConfigPath      string
	Mouse           *bool // nil follows config.yaml (default enabled)
	Agent           string
	WatchCI         time.Duration
	RefreshInterval time.Duration // Poll for display updates. WatchCI takes precedence.
	Sources         map[string]review.Source
}

type app struct {
	mouse  mouseState
	replay replayState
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
	lastRefresh            time.Time
	status                 message
	ciStatus               message
	delivery               ciDelivery
	state                  *ciStateFile
	routing                routingState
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
	agents    map[int]string
	routeErr  error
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
	a := app{Options: opts, pages: make(map[pageKey]pageData)}
	if opts.Agent != "" {
		store, err := a.openCIState()
		if err != nil {
			return err
		}
		defer store.lock.Close()
	}
	terminal, err := term.Open(os.Stdin, os.Stdout, colors.mouseEnabled(opts.Mouse))
	if err != nil {
		return err
	}
	defer terminal.Close()
	events := terminal.Events(ctx)
	resizes := make(chan os.Signal, 1)
	signal.Notify(resizes, syscall.SIGWINCH)
	defer signal.Stop(resizes)

	fetched := make(chan fetchResult, 1)
	edited := make(chan editResult, 1)
	delivered := make(chan deliveryResult, maxParallelRoutes)
	var manualTick <-chan time.Time
	if opts.Agent != "" {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		manualTick = ticker.C
	}
	var refreshTick <-chan time.Time
	if interval := opts.pollInterval(); interval > 0 {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		refreshTick = ticker.C
	}
	if opts.WatchCI > 0 {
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
	var fetchedLocale string
	refresh := func(automatic bool) {
		if a.loading {
			return
		}
		a.loading = true
		view := a.View
		fetchedLocale = view.Locale
		autoRoute := a.Agent == "auto"
		go func() {
			requestCtx, stop := context.WithTimeout(ctx, 2*time.Minute)
			defer stop()
			prs, err := source(requestCtx, view)
			result := fetchResult{prs: prs, err: err, automatic: automatic}
			if err == nil && autoRoute {
				discovery, cancel := context.WithTimeout(requestCtx, 4*time.Second)
				defer cancel()
				result.agents, result.routeErr = review.DiscoverAgents(discovery, view.Repo, prs)
			}
			fetched <- result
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
	var timer *time.Ticker
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		if a.state != nil && a.state.err != nil {
			return a.state.err
		}
		a.width, a.height, err = terminal.Size()
		if err != nil {
			return err
		}
		// Only the built-in demo has translated fixture titles.
		if a.View.Source == "demo" && a.Sources["demo"] == nil && fetchedLocale != a.View.Locale {
			refresh(true)
		}
		syncPage()
		if err := renderer.Draw(a.frame()); err != nil {
			return err
		}
		var replayTick <-chan time.Time
		if a.inReplay() && a.replay.playing && a.replayDuration() > 0 {
			if timer == nil {
				timer = time.NewTicker(80 * time.Millisecond)
				a.replay.last = time.Now()
			}
			replayTick = timer.C
		} else if timer != nil {
			timer.Stop()
			timer = nil
		}
		var retryManual <-chan time.Time
		if len(a.routing.retry) > 0 {
			retryManual = manualTick
		}
		select {
		case <-ctx.Done():
			return nil
		case <-resizes:
			a.mouse.cancel()
			a.replay.scrubbing = false
		case now := <-replayTick:
			a.tickReplay(now)
		case <-refreshTick:
			refresh(true)
		case <-retryManual:
			a.routing.queue = append(a.routing.queue, a.routing.retry...)
			a.routing.retry = nil
			a.dispatchRoute(ctx, delivered)
		case result := <-delivered:
			a.finishRoute(result)
			a.dispatchRoute(ctx, delivered)
		case result := <-fetched:
			a.loading = false
			if result.err != nil {
				a.status = message{"取得エラー · " + result.err.Error(), "Refresh failed · " + result.err.Error()}
				continue
			}
			if a.applyRefresh(result, pending) {
				cancelPage()
			}
			if a.Agent == "auto" {
				a.updateRoutes(result)
			}
			if opts.Agent != "" {
				a.resumeManual()
				if opts.WatchCI > 0 {
					a.queueRoutes(a.delivery.newlyFailed(a.prs), false)
				}
				a.dispatchRoute(ctx, delivered)
			}
		case result := <-edited:
			a.applyEdit(result)
		case result := <-pageUpdates:
			if result.serial == serial && result.key == pending {
				a.pages[result.key] = result.data
				cancelPage()
			}
		case event, ok := <-events:
			key := event.Key
			if !ok || key == 3 {
				return nil
			}
			if event.Mouse.Kind != 0 {
				key = a.mouseKey(event.Mouse, time.Now())
				if key == 0 {
					continue
				}
			} else {
				a.mouse.cancel()
				a.replay.scrubbing = false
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
