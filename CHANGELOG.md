# Changelog

## Unreleased

### Breaking changes

- Remove `--theme` and `--theme-file` from startup commands. Set `theme.base` for a built-in theme or `theme.file` for a YAML file in [config.yaml](docs/configuration.md#language-and-appearance). Relative paths start in the directory containing `config.yaml`. Inline colors override file settings.

### Added

- Set `theme.base` to `tokyo-night` or choose from eight [theme examples](https://anton-fuji.github.io/ghatop/themes.html), including Iceberg.
- Define named colors in `theme.palette` and reuse them in `theme.colors`. Customize markers, text, backgrounds, line numbers, and hunk headers in PR diffs and log comparisons.

### Changed

- Improve the contrast of selected CI failures in Tokyo Night and Mocha.

## v0.1.3

### Changed

- Outside a Git checkout, ghatop shows how to use `--repo OWNER/REPO` and exits without prompting.

### Removed

- Standard builds no longer include `ghatop demo` or its sample data. To run the offline demo from a source checkout, use `go run -tags demo ./cmd/ghatop demo`.

## v0.1.2

### Added

- Configure key bindings in YAML and enable the optional Vim preset for counts such as `5j`, `3gt` and `2]e`.
- Filter Actions by title, SHA or run number. List runs with `ghatop runs --json` and pipe plain-text logs to a pager with `ghatop logs --failed`.
- Choose the Aurora or Light theme and customize selection, branch and shortcut colors.

### Changed

- Adapt refresh intervals to CI activity, idle time and remaining API quota. Use `:sync off` for manual refresh or `:sync auto` to restore adaptive refresh.
- Show relative start times and compact durations in Actions. Qualified branch filters now match case-sensitive Git refs.
- Search within PR conversations, diffs and checks. In logs, `n` and `N` visit individual matches and preserve the selected occurrence across resizes.
- Reduce memory allocations when refreshing job lists and wrapping large logs, including lines with Japanese text or tabs.

### Fixed

- Block failure reports from the log viewer when the job details no longer confirm a failure. Press `r` to retry.
- Consume Vim counts on error jumps so the following movement uses its own count.
- Keep the scheduled refresh time in SAVER when returning from idle or leaving a job log.
- Resume theme and key binding updates after correcting an invalid config while using `--theme-file`.
- Restore the original Actions selection on search cancellation if the run or job still exists.
- Show configured keys in navigation hints and help. Recognize custom PR shortcuts starting with `Space` in Replay.
- Let a log refresh pick up a newly failed Actions job for AI sharing. Show when a rerun cancels a queued PR report.
- Keep the selected diff file across refreshes and renames. Show a notice if it disappears.
- Restore the previous zoom level when closing a job log or comparison.

### Removed

- Removed the CI Booth view, the `:booth` command and the `Space+b` shortcut. Replay remains available with `gr`.

## v0.1.1

- Start on repository Actions runs. Switch to PRs with Tab or `:prs`, or launch `ghatop prs`.
- Open the command palette in run and job lists with `:` or Ctrl+P.
- Send a verified failed Actions job to an explicit agent or adapter without a PR number.
- Reduce the cost of wrapping large ASCII logs.

## v0.1.0

### Added

- Rerun failed jobs, cancel runs and dispatch workflows from the Actions list with explicit confirmation.
- Browse repository Actions runs with `:runs`, filter by branch or status, and open jobs and logs with Enter.
- Inspect CI failures with workflow history, replay, flaky job indicators and a comparison against a successful job.
- Read structured reports with `ghatop status`, `ghatop failures` and `ghatop logs` using `--json`.
- Deliver PR failures to a trusted executable with `--agent-command`. Try the [offline examples](examples/README.md).

### Changed

- Separate Actions selection, CI history analysis and log navigation from the TUI rendering code.
- Startup uses the checkout’s GitHub origin. Outside Git, ghatop asks before opening the demo.
- Repositories with no open pull requests open the Actions list automatically.

### Fixed

- Ignore pasted confirmation keys in terminals with bracketed paste support.
- Include already failed jobs from running workflows in `failures` and `logs --failed`.
- Refresh the parent workflow when its jobs finish so the rerun menu becomes available.
- Require a new selection before copying CI context after a workflow disappears.
