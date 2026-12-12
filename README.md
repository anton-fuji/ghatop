<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop mascot">
</p>

<h1 align="center">ghatop</h1>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/anton-fuji/ghatop?logo=go&amp;logoColor=white&amp;label=Go%20%E2%89%A5" alt="Minimum Go version"></a>
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status on main"></a>
  <a href="#development"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fanton-fuji%2Fghatop%2Fcoverage-badge%2Fcoverage.json" alt="Test coverage"></a>
  <a href="#quick-start"><img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-555" alt="macOS / Linux"></a>
  <a href="https://github.com/anton-fuji/ghatop/commits/main/"><img src="https://img.shields.io/github/last-commit/anton-fuji/ghatop" alt="Last commit"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license"></a>
</p>

<p align="center">GitHub Actions and pull requests in your terminal.</p>

<p align="center">
  <a href="README.ja.md">日本語</a> ·
  <a href="#theme-reference">Themes</a>
</p>

## Quick start

Requires Go 1.27.5 or newer on macOS or Linux. The demo uses sample data and needs no GitHub sign-in.

```sh
git clone https://github.com/anton-fuji/ghatop.git
cd ghatop
go run ./cmd/ghatop demo --lang en
```

Press `4` for checks, then `gw` to open the workflow graph. Press `?` for keyboard help.

## Connect to GitHub

Install the GitHub CLI (`gh`) and sign in with `gh auth login`.

From the ghatop source directory, run `go install ./cmd/ghatop` and make sure the Go binary directory is on your `PATH`.

```sh
ghatop
```

Run `ghatop` in a Git checkout to open its GitHub `origin` and load all open PRs, following GitHub’s pages automatically. Outside a checkout, it opens the demo. To choose a repository explicitly or see only PRs with a review requested from you, use the `github` subcommand.

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang en
```

In the `github` subcommand, add `--scope all` to include all open PRs. The list initially shows PRs with failed checks. If the filter hides any loaded PRs, the list shows the count. Press `f` to change the filter.

GitHub views refresh every 30 seconds. With `ghatop github`, pass `--refresh 10s` to change the interval (5 seconds minimum) or `--refresh 0` to turn off polling. Press `r` to refresh once. Add `--watch-ci` when you want automatic reports to an agent.

The Checks tab puts failed jobs first and shows their dependencies when the workflow definition is available. Open the CI Booth with `Space` then `b` for a rundown of failed and skipped jobs. Use the Conversation and Files tabs to read the PR discussion and diff.

In Checks or the workflow graph, use `{` and `}` to select a failed job and press Enter to open its log. The viewer starts at the failed step when it can identify one. Use `/` to search, `n` and `N` to move between matches, and Esc to return. If a matrix job has multiple failed instances, switch between them with `[` and `]`.

## Replay a workflow

Press `gr` or run `:replay` to see when jobs started, overlapped, and finished. The timeline uses the latest attempt of the selected GitHub Actions run. The offline demo uses sample timings. Playback takes at most 30 seconds and never starts a new workflow.

| Control | Action |
| --- | --- |
| `Space` | Play or pause |
| `h` / `l` | Seek backward or forward |
| `gg` / `G` | Jump to the start or end |
| `j` / `k` | Scroll jobs |
| `[` / `]` | Switch runs |
| `Esc` | Return to Checks |

You can also click or drag the progress bar. Use `:ci-send` for manual sharing while Space controls playback.

## Send CI failures to Codex

Run `hc ls` in Herdr to find the name or terminal address of a Codex session.

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang en --agent SESSION
```

Press `Space` then `c`, or run `:ci-send`, to send job details and available links for the selected PR. In Checks, this sends failures from the selected run. In the log viewer, `Space` then `c` sends just the open job and the failed step name when available.

With `--watch-ci 30s`, the first successful fetch sets a baseline. Subsequent fetches report new failures, including those still failing when you restart. The minimum interval is 15 seconds. A busy agent gets a retry. Up to four destinations can receive reports in parallel, one report at a time per destination.

### Restarting ghatop

With `--agent`, ghatop saves delivery history and queued manual reports under `$XDG_STATE_HOME/ghatop/ci` (default `~/.local/state/ghatop/ci`). State is private to the current user and scoped by repository, PR scope and agent setting. Only one instance can use the same state at a time. Run without `--agent` to open another view.

On restart, ghatop checks pending reports against current failures, commit and destination. Reports interrupted mid-send require manual confirmation to avoid duplicates. To resend, select the failure and use `:ci-send`. The state file contains identifiers, delivery status and pending step names, without raw logs or PR descriptions.

### Route failures by worktree

Run this in the checkout whose GitHub `origin` you want to monitor.

```sh
ghatop github --scope all --agent auto --watch-ci 30s
```

ghatop matches the PR branch to a local Git worktree and looks for exactly one live Herdr Codex session in that directory or a subdirectory. It skips forks, detached checkouts and ambiguous matches. It checks the destination again before sending. A busy session can receive a retry. A different session cannot take over a pending report automatically.

Omit `--watch-ci` to inspect the matches and send manually. The list and Overview show the session address and delivery status. After a report, ghatop watches for a new commit and passing checks while the PR remains in the loaded set. Press `f` to see recovered PRs. Reports request a diagnosis and a proposed next step. ghatop does not edit or push code.

## Keys

| Key | Action |
| --- | --- |
| `h` / `l` | Focus the PR list or the details |
| `j` / `k`, `gg` / `G` | Move or scroll, jump to the top or bottom |
| `1` / `2` / `3` / `4` | Overview / conversation / diff / checks |
| `[` / `]` | Switch files or workflow runs |
| `gw` / `Space b` | Workflow graph / CI Booth |
| `/`, `n` / `N` | Find a PR and move between matches |
| `:` / `Ctrl+P` | Command palette |
| `Space l` | Switch Japanese and English |
| `?` / `q` | Keyboard help / quit |

## Mouse controls

Run `ghatop --mouse=false` to use native terminal text selection. To disable mouse handling by default, set `mouse: false` at the top level of `config.yaml`. Command-line flags take precedence, so `ghatop demo --mouse=true` enables it for one session.

In terminals with SGR mouse support, click a PR to select it or double-click to open its details. Click a tab to switch views. Double-click a failed job in Overview, Checks, or the workflow graph to open its log.

Scroll the pane under the pointer with the wheel. Drag the divider to resize the panes for this session. Click outside help or the command palette to dismiss it. Clicking a command selects it. Press `Enter` to run it.

## Appearance and saved views

The default theme inherits your terminal colors and background, including transparency. Use `--theme dark` for the built-in dark theme, or see the [theme reference](#theme-reference) for YAML configuration.

Press `Space` then `a` and try “add reviewers” in the offline editor. With `--ai codex`, a signed-in Codex CLI receives your request, the focused pane, and the current layout settings. Save the view with `Ctrl+S` or `:w` and reopen it with `go run ./cmd/ghatop open .tui/review.json`.

## Theme reference

ghatop reads `~/.config/ghatop/config.yaml` by default. If `XDG_CONFIG_HOME` is an absolute path, it reads `ghatop/config.yaml` under that directory. Set just the color roles you want to change.

```yaml
theme:
  base: terminal
  colors:
    active_tab_foreground: cyan
    selection_background: 236
    failure: bright-red
    dependency_line: "#708b9d"
```

### Theme loading

- A standalone theme uses top-level `base` and `colors`. Reference it with `theme.file` in `config.yaml`. Relative paths start in the directory containing `config.yaml`, and inline settings override the referenced file.
- `--theme-file ./theme.yaml` uses the standalone file for that invocation and skips the configured theme. `--theme` overrides the base theme.
- Config values accept `default`, ANSI names such as `cyan` and `bright-red`, indices `0`–`255`, and quoted hex colors. Hex colors fall back to the nearest indexed color when truecolor is unavailable.

### Color roles

| Surface | Roles |
| --- | --- |
| Text and accents | `foreground`, `muted`, `accent`, `border` |
| Backgrounds | `background`, `panel_background`, `popup_background`, `active_background`, `selection_background` |
| Active tab | `active_tab_foreground`, `active_tab_background` |
| CI and diffs | `success`, `failure`, `pending`, `dependency_line`, `diff_added`, `diff_removed` |

## Development

On pull requests and pushes to `main`, [CI](.github/workflows/ci.yml) checks formatting, runs `go vet` and tests with the race detector, and builds the CLI on Linux and macOS.

The coverage badge shows the percentage of Go statements exercised by the Linux tests. It updates after both platforms pass on `main`.

```sh
go test -race -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go vet ./...
```

| Path | Responsibility |
| --- | --- |
| [`cmd/ghatop`](cmd/ghatop) | CLI entry point and configuration paths |
| [`review`](review) | Review models, GitHub data, demo fixtures, and agent handoff |
| [`reviewui`](reviewui) | TUI event loop, key bindings, and views |
| [`screen`](screen) | Cell canvas, text measurement, and ANSI rendering |
| [`internal/term`](internal/term) | Terminal input, dimensions, and OS-specific settings |
| [`internal/workflowgraph`](internal/workflowgraph) | Job placement and dependency line routing |

## License

ghatop is available under the [MIT License](LICENSE).

<p align="center"><a href="assets/ghatop-log-mono.png">Monochrome mascot</a></p>
