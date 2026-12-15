# Changelog

## Unreleased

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
