package reviewui

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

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
	a := app{Options: opts, pages: make(map[pageKey]pageData)}
	if opts.Agent != "" {
		if err := a.openCIState(); err != nil {
			return err
		}
		defer a.notifications.Close()
	}
	terminal, err := term.Open(os.Stdin, os.Stdout, colors.mouseEnabled(opts.Mouse))
	if err != nil {
		return err
	}
	defer terminal.Close()
	defer a.restorePreferences()()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	events := terminal.Events(ctx)
	resizes := make(chan os.Signal, 1)
	signal.Notify(resizes, syscall.SIGWINCH)
	defer signal.Stop(resizes)

	loop := newEventLoop(&a, source, events, resizes)
	return loop.run(ctx, terminal.Size, renderer.Draw)
}
