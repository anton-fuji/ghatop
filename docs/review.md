# Review a pull request

[日本語](review.ja.md) · [ghatop](../README.md)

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
| `gw` | Workflow graph |
| `gd` / `gf` | Compare logs / open the source location from a failed job log |
| `ga` / `:radar` | Find jobs with inconsistent results |
| `gh` / `gr` | Compare CI history / replay the selected run |
| `/`, `n` / `N` | Search the current view and move between matches |
| `:` / `Ctrl+P` | Command palette |
| `Space l` | Switch Japanese and English |
| `?` / `q` | Keyboard help / quit |

`/` searches PRs in the list or overview, authors and messages in Conversation, the current filename and patch in Diff, and job names in Checks. Wrapped lines count once. Use `:noh` to clear the current search or `s` to search PRs from a detail view.

Recall previous searches with `↑` / `↓`. Each view keeps up to 50 entries in memory until exit. Use `Ctrl+A` / `Ctrl+E` for start/end, `Ctrl+U` to delete to the start, `Ctrl+W` to delete a word and `Ctrl+H` for backspace. See [Vim mode and keybindings](configuration.md#keybindings).

### Open or copy a GitHub link

Use `o` (`:open`) or `y` (`:copy`) in a GitHub view. The list targets the selected PR, even when the preview shows Checks. Checks and Graph target the selected failed job. With no failed job selected, they target the workflow run, as does Replay. The log targets the displayed job, including the selected matrix instance.

macOS uses `open` and `pbcopy`. On Linux, install `xdg-open` for browser access and one of `wl-copy`, `xclip` or `xsel` for clipboard access.

### Inspect a failed job

Press `4` to open Checks. The first visit prioritizes a run with failed jobs. Switch runs with `[` / `]` to keep following that run across refreshes. When the workflow definition is available, `gw` shows job dependencies.

1. In Checks or the graph, select a failed job with `{` / `}` and press `Enter`. The log opens near the first diagnostic in the failed step when available. The header shows the source file and line if detected.
2. Press `]e` or `[e` to jump to the next or previous diagnostic marked with `!`. With the Vim preset, `2]e` jumps forward two diagnostics and `2[e` jumps back two.
3. Search with `/` and jump between matches with `n` / `N`. The highlight follows each occurrence, even on the same line. For matrix jobs, press `[` or `]` alone to switch between failed instances.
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
