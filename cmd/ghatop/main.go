package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/reviewui"
)

const usage = `Usage:
  ghatop [--mouse=false] Open the current GitHub repo (demo outside Git)
  ghatop doctor [--lang ja|en] [--repo OWNER/REPO] [--mouse=false]
  ghatop demo [--lang ja|en] [--ai local|codex] [--save FILE]
  ghatop github [--repo OWNER/REPO] [--scope requested|all] [--lang ja|en] [--ai local|codex] [--save FILE]
  ghatop open FILE [--lang ja|en] [--ai local|codex] [--save FILE]

GitHub repo: Without --repo, use the checkout's GitHub origin.
             Bare ghatop uses scope all; ghatop github uses requested.
             Both remember the filter and pane width per repo on exit.
Refresh:   --refresh 30s (GitHub views by default)
           Use 0 to disable or an interval of at least 5s.
GitHub CI: --agent SESSION|auto [--watch-ci 30s]
           auto matches a unique local Herdr Codex session by Git worktree.
           --watch-ci sets the refresh interval and enables notifications.
           Space+c sends selected failures · :ci-send

Mouse:     --mouse=false or --mouse=true (overrides config.yaml)
Appearance: --theme terminal|dark [--theme-file FILE]
Config: $XDG_CONFIG_HOME/ghatop/config.yaml or ~/.config/ghatop/config.yaml

Keys: ? help · : or Ctrl+P command palette · hjkl navigate · gg/G top/end
      Ctrl+U/D half-page · Ctrl+B/F page
      gt/gT next/previous tab · 1 Overview · 2 Talk · 3 Diff · 4 Checks
      / find · n/N matches · Space+a edit · Space+b booth · Space+l language
      gw workflow graph · gr CI replay · [ ] switch file or run · K full PR title
      o open URL · y copy URL · :reset clear search and reset filter and pane width
      :w save · :q quit
      Tab switch panes · f filter · r refresh
`

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Print(usage)
	} else if err != nil {
		fmt.Fprintln(os.Stderr, "ghatop:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "doctor" {
		return runDoctor(os.Stdout, args[1:])
	}
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	opts.ConfigPath = userConfigPath()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()
	return reviewui.Run(ctx, opts)
}

func userConfigPath() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "ghatop", "config.yaml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "ghatop", "config.yaml")
}

func parseArgs(args []string) (reviewui.Options, error) {
	opts := reviewui.Options{View: review.DefaultView(), Path: ".tui/review.json"}
	if len(args) == 0 || args[0] == "--mouse" || strings.HasPrefix(args[0], "--mouse=") {
		repo, err := detectGitHubOrigin()
		switch {
		case errors.Is(err, errNoGitRepository):
			args = append([]string{"demo"}, args...)
		case err != nil:
			return opts, originError(err)
		default:
			args = append([]string{"github", "--repo", repo, "--scope", "all"}, args...)
		}
	}
	command, args := args[0], args[1:]
	switch command {
	case "-h", "--help", "help":
		return opts, flag.ErrHelp
	case "demo":
	case "github":
		opts.View.Source = "github"
		opts.RememberView = true
	case "open":
		if len(args) == 0 || args[0] == "" {
			return opts, errors.New("open requires a view file")
		}
		opts.Path, args = args[0], args[1:]
		view, err := review.Load(opts.Path)
		if err != nil {
			return opts, err
		}
		opts.View = view
	default:
		return opts, fmt.Errorf("unknown command %q (try ghatop --help)", command)
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	mouse := flags.Bool("mouse", true, "enable mouse controls")
	flags.StringVar(&opts.View.Locale, "lang", opts.View.Locale, "display language")
	flags.StringVar(&opts.AI, "ai", "local", "local demo editor or Codex")
	flags.StringVar(&opts.Theme, "theme", "", "inherit the terminal theme or use the built-in dark theme")
	flags.StringVar(&opts.ThemeFile, "theme-file", "", "load color overrides from a YAML file")
	flags.StringVar(&opts.Path, "save", opts.Path, "view save path")
	flags.StringVar(&opts.Agent, "agent", "", "Herdr target session or auto for worktree routing")
	flags.DurationVar(&opts.WatchCI, "watch-ci", 0, "poll CI and report new failures after the first scan")
	var defaultRefresh time.Duration
	if opts.View.Source == "github" {
		defaultRefresh = 30 * time.Second
	}
	flags.DurationVar(&opts.RefreshInterval, "refresh", defaultRefresh, "refresh a GitHub view without sending notifications")
	if command == "github" {
		flags.StringVar(&opts.View.Repo, "repo", "", "GitHub owner/repo")
		flags.StringVar(&opts.View.Scope, "scope", "requested", "requested or all")
	}
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if opts.AI != "local" && opts.AI != "codex" {
		return opts, fmt.Errorf("unknown editor %q", opts.AI)
	}
	if opts.Path == "" {
		return opts, errors.New("save path is empty")
	}
	repoProvided := false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "mouse":
			opts.Mouse = mouse
		case "repo":
			repoProvided = true
		}
	})
	if command == "github" && !repoProvided {
		repo, err := detectGitHubOrigin()
		if err != nil {
			return opts, originError(err)
		}
		opts.View.Repo = repo
	}
	return opts, opts.View.Validate()
}
