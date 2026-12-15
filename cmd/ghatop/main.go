package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/reviewui"
)

const usage = `Usage:
  ghatop [--repo OWNER/REPO] [--scope all|requested] [options]
  ghatop prs [options]        Start on pull requests
  ghatop github [options]     Alias with --scope requested by default
  ghatop demo [display options]
  ghatop doctor [--lang ja|en] [--repo OWNER/REPO] [--mouse=false]
  ghatop runs|status|failures --json [--run ID] [--repo OWNER/REPO]
  ghatop logs (--failed | --job ID) [--run ID] [--json] [--repo OWNER/REPO]
  ghatop --version

GitHub:    Open recent Actions runs for the checkout's GitHub origin.
           Tab or :prs switches to pull requests. :runs returns to Actions.
           --scope requested starts on PRs awaiting your review.
           Outside Git, prompts before opening a demo.
           Remembers the filter and pane width per repository on exit.
Refresh:   Adaptive by default (30s normally, 15s during active runs).
           --refresh 10s sets a fixed interval (at least 5s), 0 disables polling.
           Space+s toggles polling · :sync auto|off|10s
GitHub CI: --agent SESSION|auto OR --agent-command EXE [--watch-ci 30s]
           EXE reads one failure report as JSON on stdin. Exit 75 if busy.
           auto matches a unique local Herdr Codex session by Git worktree.
           --watch-ci sets the refresh interval and enables notifications.
           Space+c sends selected failures · :ci-send

Display:   --lang ja|en (default: config.yaml, then system locale)
           --mouse=false or --mouse=true (overrides config.yaml)
           --theme terminal|dark|aurora|light [--theme-file FILE]
Config:    $XDG_CONFIG_HOME/ghatop/config.yaml or ~/.config/ghatop/config.yaml

Actions:   Enter jobs/log · a manage · / filter · Esc back
           :context inspect failed job JSON · :timeline PR events
Keys: ? help (/ to search) · : or Ctrl+P command palette · hjkl navigate
      gg/G top/end · Ctrl+U/D half-page · Ctrl+B/F page
      gt/gT next/previous tab · 1 Overview · 2 Talk · 3 Diff · 4 Checks
      / find · n/N matches · Space+l language
      gw workflow graph · gr CI replay · [ ] switch file or run · K full PR title
      o open URL · y copy URL · :reset clear search and reset filter and pane width
      Tab switch panes · f filter · r refresh · :q quit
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

// releaseVersion is set only by tagged builds.
var releaseVersion string

func version() string {
	if releaseVersion != "" {
		return releaseVersion
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				return fmt.Sprintf("dev (%s)", setting.Value[:min(12, len(setting.Value))])
			}
		}
	}
	return "dev"
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "runs", "status", "failures", "logs":
			return runReportCommand(os.Stdout, args[0], args[1:])
		case "doctor":
			return runDoctor(os.Stdout, args[1:])
		case "--version", "version":
			if len(args) != 1 {
				return errors.New("usage: ghatop --version")
			}
			fmt.Println("ghatop", version())
			return nil
		}
	}
	opts, err := parseArgs(args)
	if errors.Is(err, errOfferDemo) {
		if !term.IsTerminal(os.Stdin) || !term.IsTerminal(os.Stdout) {
			return originError(errNoGitRepository, opts.View.Locale)
		}
		if !confirmDemo(os.Stdin, os.Stdout, opts.View.Locale) {
			return nil
		}
	} else if err != nil {
		return err
	}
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

func systemLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			lang, _, _ := strings.Cut(strings.ToLower(value), ".")
			if lang == "ja" || strings.HasPrefix(lang, "ja_") || strings.HasPrefix(lang, "ja-") {
				return "ja"
			}
			break
		}
	}
	return "en"
}

func configuredView(path string) (review.View, error) {
	view := review.DefaultView()
	view.Locale = systemLanguage()
	err := reviewui.ApplyViewConfig(path, &view)
	return view, err
}

func parseArgs(args []string) (reviewui.Options, error) {
	opts := reviewui.Options{ConfigPath: userConfigPath()}
	command := "ghatop"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command, args = args[0], args[1:]
		switch command {
		case "help":
			return opts, flag.ErrHelp
		case "github", "prs", "demo":
		default:
			return opts, fmt.Errorf("unknown command %q (try ghatop --help)", command)
		}
	}
	opts.View = review.DefaultView()
	opts.View.Locale = systemLanguage()
	configErr := opts.ApplyStartupConfig()
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	mouse := flags.Bool("mouse", true, "enable mouse controls")
	flags.StringVar(&opts.View.Locale, "lang", opts.View.Locale, "display language")
	flags.StringVar(&opts.Theme, "theme", "", "color theme (terminal, dark, aurora, light)")
	flags.StringVar(&opts.ThemeFile, "theme-file", "", "load color overrides from a YAML file")
	var repo string
	scope := "all"
	if command == "github" {
		scope = "requested"
	}
	if command != "demo" {
		flags.StringVar(&repo, "repo", "", "GitHub owner/repo")
		flags.StringVar(&scope, "scope", scope, "requested or all")
		flags.StringVar(&opts.Agent, "agent", "", "Herdr target session or auto for worktree routing")
		flags.StringVar(&opts.AgentCommand, "agent-command", "", "executable receiving a JSON report on stdin")
		flags.DurationVar(&opts.WatchCI, "watch-ci", 0, "poll CI and report new failures after the first scan")
		flags.DurationVar(&opts.RefreshInterval, "refresh", opts.RefreshInterval, "use a fixed refresh interval (at least 5s) or 0 for manual refresh")
	}
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if configErr != nil {
		return opts, configErr
	}
	if err := opts.View.Validate(); err != nil {
		return opts, err
	}
	repoProvided, requiresRepo := false, command == "github" || command == "prs"
	var agentSet, commandSet bool
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "mouse":
			opts.Mouse = mouse
		case "repo":
			repoProvided = true
		case "agent":
			agentSet, requiresRepo = true, true
		case "agent-command":
			commandSet, requiresRepo = true, true
		case "refresh":
			opts.Adaptive = false
			requiresRepo = true
		case "scope", "watch-ci":
			requiresRepo = true
		}
	})
	if command == "demo" {
		opts.Adaptive, opts.RefreshInterval = false, 0
		return opts, nil
	}
	if agentSet && commandSet {
		return opts, errors.New("choose either --agent or --agent-command")
	}
	if commandSet && strings.TrimSpace(opts.AgentCommand) == "" {
		return opts, errors.New("--agent-command requires an executable")
	}
	if !repoProvided {
		var err error
		repo, err = detectGitHubOrigin()
		if errors.Is(err, errNoGitRepository) && !requiresRepo {
			opts.Adaptive, opts.RefreshInterval = false, 0
			return opts, errOfferDemo
		}
		if err != nil {
			return opts, originError(err, opts.View.Locale)
		}
	}
	opts.View.Source, opts.View.Repo, opts.View.Scope = "github", repo, scope
	opts.View.Filter = review.All
	opts.StartOnPRs = command == "prs" || command == "github" || scope == "requested"
	opts.RememberView = true
	return opts, opts.View.Validate()
}

var errOfferDemo = errors.New("outside Git: offer demo")

func confirmDemo(in io.Reader, out io.Writer, lang string) bool {
	if lang == "ja" {
		fmt.Fprint(out, "Gitリポジトリではありません。デモを開きますか？ (y/N): ")
	} else {
		fmt.Fprint(out, "Not in a Git repository. Open the demo? (y/N): ")
	}
	answer, err := bufio.NewReader(in).ReadString('\n')
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true
	}
	return false
}
