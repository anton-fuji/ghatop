<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop mascot">
</p>

<h1 align="center">ghatop</h1>

<p align="center">
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status on main"></a>
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml/badge.svg?branch=main" alt="Security checks on main"></a>
  <a href="#development"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fanton-fuji%2Fghatop%2Fcoverage-badge%2Fcoverage.json" alt="Test coverage"></a>
  <a href="#install"><img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-555" alt="macOS / Linux"></a>
  <a href="https://github.com/anton-fuji/ghatop/commits/main/"><img src="https://img.shields.io/github/last-commit/anton-fuji/ghatop" alt="Last commit"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license"></a>
</p>

<p align="center">A GitHub Actions TUI for macOS and Linux.<br>Compare logs, rerun jobs, and share failures with your AI agent as JSON.</p>

<p align="center">
  <a href="README.ja.md">日本語</a> ·
  <a href="#install">Install</a> ·
  <a href="#manage-actions">Actions</a> ·
  <a href="#use-with-agents-and-scripts">AI &amp; JSON</a> ·
  <a href="#keys">Keys</a> ·
  <a href="#replay-a-workflow">Replay</a> ·
  <a href="#theme-reference">Themes</a>
</p>

<p align="center">
  <a href="assets/ghatop-demo.gif"><img src="assets/ghatop-demo.gif" width="100%" alt="ghatop demo tracing a failed integration test on PR #128 through the dependency graph and job log, comparing eight runs, and replaying the workflow."></a>
</p>

## Install

[![Homebrew](https://img.shields.io/badge/Homebrew-292E36?style=flat-square&logo=homebrew&logoColor=FBB040)](#homebrew)
[![Go](https://img.shields.io/badge/Go-292E36?style=flat-square&logo=go&logoColor=5AD6EF)](#go)
[![Nix](https://img.shields.io/badge/Nix-292E36?style=flat-square&logo=nixos&logoColor=9CBFF5)](#nix)
[![GitHub Releases](https://img.shields.io/badge/GitHub%20Releases-292E36?style=flat-square&logo=github&logoColor=white)](#github-releases)

Choose an installation method for macOS or Linux.

### Homebrew

Available after the first release and tap update.

```sh
brew install anton-fuji/tap/ghatop
```

### Go

Requires Go 1.27.5 or later.

```sh
go install github.com/anton-fuji/ghatop/cmd/ghatop@latest
```

Add the Go binary directory (`GOBIN`, by default `$(go env GOPATH)/bin`) to your `PATH`.

### Nix

Enable flakes to install the development build.

```sh
nix profile install github:anton-fuji/ghatop
```

To try the demo without installing ghatop, run this instead.

```sh
nix run github:anton-fuji/ghatop -- demo --lang en
```

### GitHub Releases

After the first release, get a prebuilt binary from [GitHub Releases](https://github.com/anton-fuji/ghatop/releases).

1. Download `checksums.txt` and the archive for your OS (`darwin` for macOS or `linux`) and CPU (`arm64` or `amd64`).
2. Verify the archive’s SHA-256 against `checksums.txt`.
3. Extract the archive and place `ghatop` in a directory on your `PATH`.

## Connect to GitHub

Install the GitHub CLI (`gh`) and sign in with `gh auth login`. Homebrew includes `gh` as a dependency.

In the repository you want to review, run `ghatop` to see open PRs and their diffs. Type `:runs` and press `Enter` to open Actions. Press `Space` then `l` to switch between Japanese and English.

| Command | Pull requests fetched |
| --- | --- |
| `ghatop` | All open PRs in the current repository |
| `ghatop --scope requested` | Open PRs that need your review in the current repository |
| `ghatop --repo OWNER/REPO` | All open PRs in the specified repository |

Run `ghatop` anywhere in a Git checkout to use its GitHub `origin`. Outside Git, press `Enter` to exit or `y` to try the demo. ghatop never initializes a repository.

Actions lists the latest 30 runs across the repository, including pushes and scheduled workflows. This list opens automatically when there are no open PRs.

The first launch shows all open PRs. Press `f` to filter by CI status. Later sessions restore your last filter and pane width. The legacy `ghatop github` command defaults to `--scope requested`.

The header counts PRs by CI status. When space permits, a separate meter below the list counts individual checks.

GitHub data refreshes every 30 seconds. Press `r` to refresh now. Use `ghatop --refresh 10s` to change the interval (minimum 5 seconds) or `--refresh 0` to disable polling.

The header shows the time since the last successful refresh, e.g. `↻ 12s`. A failed refresh leaves a `!` until the next success. In Overview, Checks and Graph, a `✦` marks jobs whose status changed for three seconds.

During automatic refresh, `● LIVE` indicates that the last GitHub update succeeded. A spinner marks running jobs.

Enter `:api` to see remaining REST and GraphQL quotas, local reset times and the sample time. On wide screens the header shows the lower remaining percentage, with `!` at 10% or less. ghatop samples quotas after a successful PR fetch at most once every five minutes. In the popup, press `r` for a fresh sample or `Esc` to return. The demo uses sample values.

<details>
<summary>Polling, rate limits and saved display settings</summary>

The header shows the current polling state. On wide terminals, the `SYNC` bar counts down to the next poll.

| State | What happens |
| --- | --- |
| `FETCH` | ghatop is fetching PRs. You can browse the last successful results. |
| `RETRY` | After a failed poll, the interval doubles up to five minutes. Longer configured intervals stay unchanged. Press `r` to retry immediately. A successful refresh restores your interval. |
| `LIMIT` | GitHub has throttled requests. Automatic refreshes, manual refreshes and new detail requests pause until the displayed countdown ends. |

If a detail request times out or encounters a temporary connection or server error, ghatop retries once after three seconds while the page remains visible. Press `r` to retry immediately. This retry excludes authentication and permission failures.

When available, ghatop uses GitHub’s retry or reset time. If the CLI reports an exhausted primary quota without a reset time, ghatop checks the quota once. If the deadline is still unknown, the pause starts at one minute and doubles on repeated limits, up to 15 minutes. With polling disabled, press `r` after the pause.

Each poll checks CI for all PRs in scope. For unchanged PRs, ghatop reuses labels, assignees, diff statistics and other details. New or updated PRs may require an extra fetch. Pressing `r` fetches all details, as does the first poll at least five minutes after the last full refresh.

On exit, ghatop saves filter and pane width changes per repository under `$XDG_STATE_HOME/ghatop/views` (default `~/.local/state/ghatop/views`). The demo ignores these settings.

</details>

### Open a log from Actions

1. Enter `:runs` to list recent runs.
2. Press `/`, type `branch:main status:failure` and press `Enter` to show failures on main. Add `workflow:ci` to narrow the list by workflow name.
3. Select a run with `j` / `k` and press `Enter` to see its jobs. Select a job and press `Enter` again to read its log.

Press `Esc` to clear a filter or go back, and `?` for controls on the current screen. Use `o` to open the selected run or job on GitHub and `y` to copy its URL. If a refresh removes the selection, use `j` / `k` or click a row to select again.

Active runs show elapsed time. A leading `~` marks an estimate from the run start to its last update. Job durations use start and completion times, excluding queue time. A dash (`—`) indicates missing timing data or a job that hasn't started.

### Manage Actions

1. Select a run in `:runs` and press `a`. Depending on its state, you can rerun failed jobs, rerun all jobs, cancel a run or dispatch the selected workflow. For a single job, press `a` in the job list. Reruns include dependent jobs.
2. Choose with `j` / `k` and `Enter`. For a workflow that supports `workflow_dispatch`, enter a branch or tag and optional string inputs such as `{"environment":"staging"}`. Keep secrets out of these fields.
3. Review the target and press uppercase **`Y`** to confirm. Press `Esc` to back out.

These operations require Actions write access. ghatop rechecks the target before rerunning or cancelling. It never retries a write automatically. If the outcome is unknown, check GitHub before repeating the action.

On terminals with bracketed paste, paste a branch or JSON as a single line. Multiline pastes are rejected. Press `Ctrl+U` to clear the field and type `Y` directly to confirm.

### Troubleshoot a connection

Run `ghatop doctor --lang en` in the checkout, or add `--repo OWNER/REPO`. It checks Git, GitHub CLI sign-in, access to the PR list, API quotas, terminal colors, configuration, mouse settings and the optional Herdr CLI. The report omits tokens, account names, repository names and local paths. You can paste it into an issue.

If PRs fail to load, follow the on-screen hint and press `r` to retry. A missing repository can also mean that your account lacks access.

## Keys

Run `ghatop demo --lang en` to try these keys without signing in to GitHub. On the first PR, press `4` then `Enter` to open the failed job’s log.

| Key | Action |
| --- | --- |
| `h` / `l` | Focus the PR list or the details |
| `j` / `k`, `gg` / `G` | Move or scroll, jump to the top or bottom |
| `1` / `2` / `3` / `4` | Overview / conversation / diff / checks |
| `[` / `]` | Switch files or workflow runs |
| `f` / `r` | Cycle CI filters / refresh now |
| `K` | Show the full PR title |
| `o` / `y` | Open in the browser / copy the URL |
| `z` / `:zoom` | Expand the current pane. Repeat to restore the previous layout. |
| `:runs` | See the latest 30 Actions runs across the repository |
| `:api` | View GitHub API quotas |
| `:reset` | Clear search and reset the filter and pane width |
| `gw` / `Space b` | Workflow graph / CI Booth |
| `gd` / `gf` | Compare logs / open the source location from a failed job log |
| `ga` / `:radar` | Find jobs with inconsistent results |
| `gh` / `gr` | Compare CI history / replay the selected run |
| `/`, `n` / `N` | Find a PR and move between matches |
| `:` / `Ctrl+P` | Command palette |
| `Space l` | Switch Japanese and English |
| `?` / `q` | Keyboard help / quit |

### Open or copy a GitHub link

Use `o` (`:open`) or `y` (`:copy`) in a GitHub view. The list targets the selected PR, even when the preview shows Checks. Checks and Graph target the selected failed job. With no failed job selected, they target the workflow run, as do Replay and CI Booth. The log targets the displayed job, including the selected matrix instance.

macOS uses `open` and `pbcopy`. On Linux, install `xdg-open` for browser access and one of `wl-copy`, `xclip` or `xsel` for clipboard access.

### Inspect a failed job

Press `4` to open Checks. The first visit prioritizes a run with failed jobs. Switch runs with `[` / `]` to keep following that run across refreshes. When the workflow definition is available, `gw` shows job dependencies. Press `Space` then `b` to open the CI Booth for a rundown of failed and skipped jobs.

1. In Checks or the graph, select a failed job with `{` / `}` and press `Enter`. The log opens near the first diagnostic in the failed step when available. The header shows the source file and line if detected.
2. Press `]e` or `[e` to jump to the next or previous diagnostic marked with `!`.
3. Search with `/` and jump between matches with `n` / `N`. For matrix jobs, press `[` or `]` alone to switch between failed instances.
4. Press `Esc` to return.

For long logs, ghatop keeps up to 2,500 lines around the failure. `↑503` means 503 lines were omitted above and `↓70` means 70 below. At the 8 MiB download limit, `↓?` or `↓70+` indicates an unknown tail. If the failure is missing and the failed step is known, ghatop requests that step separately. The **Step** label indicates step-relative line numbers.

### Compare a failure with the last success

In a failed job log, press `gd` (`:failure-diff`). Among the last eight completed runs of the same workflow on the same branch and head repository, ghatop finds the most recent success before the selected run. The job name must match uniquely, including matrix labels.

The comparison ignores leading timestamps. Lines marked `-` appeared only in the successful log and `+` only in the failed log. A **Truncated** label means the comparison covers only the available lines. Search with `/` and press `Esc` to return to the same place in the original log.

### Open the source location

In the original log, press `gf` (`:source`) to open the file and line from the selected diagnostic or search match in `$EDITOR` (default `vi`). The demo only displays the location.

Supported diagnostics include TypeScript’s `src/test.ts(7,15)` and Java’s `Foo.java:42`. Quoted arguments such as `EDITOR='nvim -c "set number"'` are supported. There is no shell expansion or command substitution.

The checkout’s `origin` must match the repository being viewed. ghatop opens only a unique Git-tracked regular file and rejects symlinks. Line numbers may differ if your local code has changed since the CI run.

### Mouse controls

In terminals with SGR mouse support, click a PR to select it or double-click to open its details. Click a tab to switch views. Double-click a failed job in Overview, Checks, or the workflow graph to open its log.

Scroll the pane under the pointer with the wheel. Drag the divider to resize the panes. GitHub sessions remember the width per repository. Click outside help or the command palette to dismiss it. Clicking a command selects it. Press `Enter` to run it.

Run `ghatop --mouse=false` to use native terminal text selection. To disable mouse handling by default, set `mouse: false` at the top level of `config.yaml`. Command-line flags take precedence, so `ghatop demo --mouse=true` enables it for one session.

## Compare CI history

Press `gh` or enter `:history` to compare up to eight completed runs of the same workflow on the same head repository and branch. Columns run from oldest to newest. Only the latest attempt of each run counts. Switch workflows with `[` / `]` and return to Checks with `Esc`.

- Pass rate counts successes over successes, failures and timeouts. Other outcomes such as skipped and cancelled jobs (`−`), missing jobs (`·`) and duplicate names within a run (`?`) are excluded.
- A `~` marks jobs that switched between passing and failing at least twice. This can help spot flaky tests, though code changes can also explain the pattern.
- The duration chart shows the latest run time and its percentage change from the previous run when available.
- With at least four runs and enough space, the table compares each job’s pass rate in the first and second halves of the history.

History, Flaky Radar and log comparisons share the run list for the same PR and workflow run. The timestamp shows when ghatop read the list from GitHub CLI, which may cache it for one minute. Press `r` in any of these views to bypass the list cache and update all three views. Completed job data stays cached for 24 hours per attempt.

### Spot inconsistent jobs with Flaky Radar

Press `ga` (`:radar`) to rank jobs by changes between passing and failing. A retry that differs from the previous attempt takes priority, followed by different outcomes on the same commit. These signals can also reflect changes in the environment.

Only Radar fetches the previous attempt of retried runs. Pass rates and flip counts still use the latest attempt of each run. Press `gh` for the history chart.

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

## Use with agents and scripts

You can use ghatop on its own or share JSON with your preferred AI agent. No agent or plugin is required to generate a report.

1. Select a PR and press `4` then `Enter` to inspect a failed job.
2. Type `:context` and press `Enter`. Review the JSON and press `y` to copy it.
3. Remove sensitive details before pasting the report into your agent. Try asking, “Which step failed, and what evidence should I check next?”

The report can include the failed step, source location, a successful run for comparison and recent results, depending on what you’ve opened. It excludes raw log lines.

Try the sample prompts for [Codex](examples/agents/codex.md) and [Claude Code](examples/agents/claude-code.md) with [fictional CI data](examples/agent-command/failure.json).

Open `:timeline` to see up to 100 events from the current session, newest first. It tracks PR failures, notification outcomes, new commits and recovery.

### Read JSON without opening the TUI

List failed jobs in the current repository. Add `--repo OWNER/REPO` to target another repository.

```sh
ghatop failures --json
```

Check recent workflow runs.

```sh
ghatop status --json
```

Get failed job logs by run ID.

```sh
ghatop logs --failed --json --run 123456
```

Get a log by job ID.

```sh
ghatop logs --job 987654 --json
```

The default window covers the latest 30 runs. Use `--run ID` for older runs or to include jobs in `status`. Output uses `schema_version: 1`. Check `truncated` for omitted data. Reports include up to 100 jobs or five log excerpts of up to 80 lines and 32 KiB each. Only `logs` reads log text. Review it for secrets and untrusted instructions before sharing it with an agent.

`failures` and `logs --failed` include jobs that already failed while the workflow is still running. See the [JSON schemas and sample reports](schemas/).

### Forward new PR failures to an agent

Replace `/path/to/adapter` with a trusted executable that reads JSON from stdin. Try the [local inbox](examples/README.md#save-a-failure-locally) before connecting an agent.

```sh
ghatop --agent-command /path/to/adapter --watch-ci 30s
```

Omit `--watch-ci 30s` for manual delivery only. For direct delivery to a Codex session, see the optional [Herdr integration](docs/integrations/herdr.md). Choose either `--agent-command` or `--agent`.

The executable receives no arguments and one JSON line on stdin containing `repo` and `failures`, without log text. Exit with `0` after accepting the report. Return `75` only if nothing was accepted and retrying is safe. Other nonzero exits and timeouts after launch have an unknown outcome and are never retried automatically.

### Choose what to send

Press `Space` then `c`, or run `:ci-send`, to send failed job details and available links.

| View | What gets sent |
| --- | --- |
| List, Overview, Conversation, Files | Failed jobs on the selected PR |
| Checks, Graph, History, Radar, Replay, CI Booth | Failed jobs in the selected run |
| Log | Only the open job, including the failed step name when available |
| Log comparison | The failed job and the successful run and job IDs. Log text stays local. |

If a refresh moves the selection to another PR, manual sharing pauses. Press `Enter` to select the highlighted PR or click the intended row before sending. Automatic reporting continues independently.

### Report new failures automatically

With `--watch-ci 30s`, the first successful fetch sets a baseline. Subsequent fetches report new failures, including those still failing when you restart. The minimum interval is 15 seconds. `--watch-ci` takes precedence over `--refresh`.

ghatop retries delivery when a session is busy. Up to four destinations can receive reports in parallel, one report at a time per destination.

After a report, ghatop watches for a new commit and passing checks while the PR remains in the loaded set. Press `f` to see recovered PRs.

<details>
<summary>Restarting ghatop</summary>

With `--agent` or `--agent-command`, ghatop saves delivery history and queued manual reports under `$XDG_STATE_HOME/ghatop/ci` (default `~/.local/state/ghatop/ci`). State is private to the current user and scoped by repository, PR scope and destination. Only one instance can use the same state at a time. To open another view, omit the destination flag and `--watch-ci`.

After a PR or failed job has been absent for 30 days, the next successful refresh removes its history if it is still absent. Pending deliveries keep their history. If the same failure returns after removal, ghatop treats it as new.

On restart, ghatop checks pending reports against current failures, commit and destination. Reports interrupted mid-send require manual confirmation to avoid duplicates. To resend, select the failure and use `:ci-send`. The state file contains identifiers, delivery status and pending step names, without raw logs or PR descriptions.

</details>

## Language and appearance

The default theme inherits your terminal colors and background, including transparency. Use `--theme dark` for the built-in dark theme, or see the [theme reference](#theme-reference) for YAML configuration.

ghatop uses Japanese for Japanese locales and English otherwise. It checks `LC_ALL`, `LC_MESSAGES` and `LANG` in that order. Set `lang` in `config.yaml` to override the locale or use `ghatop --lang ja` for one session.

Use `details` to choose and order fields in the PR overview. The default is `[ci, branches]`.

## Theme reference

ghatop reads `~/.config/ghatop/config.yaml` by default. If `XDG_CONFIG_HOME` is an absolute path, it reads `ghatop/config.yaml` under that directory. Set just the color roles you want to change.

```yaml
lang: en
details: [ci, author, reviewers, branches, url]
theme:
  base: terminal
  colors:
    active_tab_foreground: cyan
    selection_background: 236
    failure: bright-red
    dependency_line: "#708b9d"
```

### Theme loading

Color changes appear within about a second. Invalid edits leave the last working colors in place until you fix the file. Restart ghatop after changing `mouse`, `lang` or `details`.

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

[Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [Security policy](SECURITY.md) · [Release process](RELEASING.md)

On pull requests and pushes to `main`, [CI](.github/workflows/ci.yml) checks formatting, runs `go vet` and tests with the race detector, and builds the CLI on Linux and macOS.

The coverage badge shows the percentage of Go statements exercised by the Linux tests. It updates after both platforms pass on `main`.

```sh
go test -race -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go vet ./...
```

Golden tests compare the Japanese and English dashboards with saved snapshots. After an intentional UI change, run `go test ./reviewui -run '^TestDashboardGolden$' -update-golden` and inspect the diff.

Linux CI fuzzes text layout and terminal input for five seconds each. The job summary reports rendering time and memory allocations. Run `go test ./reviewui -run '^$' -bench '^BenchmarkDashboard$' -benchmem` to measure locally.

| Path | Responsibility |
| --- | --- |
| [`cmd/ghatop`](cmd/ghatop) | CLI entry point and configuration paths |
| [`review`](review) | Review models, GitHub data, demo fixtures, and agent handoff |
| [`reviewui`](reviewui) | TUI event loop, key bindings, and views |
| [`screen`](screen) | Cell canvas, text measurement, and ANSI rendering |
| [`internal/actionsview`](internal/actionsview) | Run and job selection, filtering, and refresh |
| [`internal/citrends`](internal/citrends) | Workflow history aggregation and Flaky Radar analysis |
| [`internal/logview`](internal/logview) | Log wrapping, search, and diagnostic navigation |
| [`internal/notification`](internal/notification) | CI notification queue, retries, and delivery history |
| [`internal/term`](internal/term) | Terminal input, dimensions, and OS-specific settings |
| [`internal/workflowgraph`](internal/workflowgraph) | Job placement and dependency line routing |

## License

ghatop is available under the [MIT License](LICENSE).

<p align="center"><a href="assets/ghatop-log-mono.png">Monochrome mascot</a></p>
