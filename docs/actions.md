# GitHub Actions and pull requests

[日本語](actions.ja.md) · [ghatop](../README.md)

## Connect to GitHub

Install the GitHub CLI (`gh`) and sign in with `gh auth login`. Homebrew includes `gh` as a dependency.

ghatop opens Actions with the latest 30 runs, including pushes and scheduled workflows. Press `Tab` or enter `:prs` to switch to pull requests. Enter `:runs` to return to Actions. To start on pull requests, run `ghatop prs`.

| Command | Initial view |
| --- | --- |
| `ghatop` | Recent Actions runs |
| `ghatop prs` | All open PRs |
| `ghatop --scope requested` | Open PRs that need your review in the current repository |
| `ghatop --repo OWNER/REPO` | Actions runs in the specified repository |

Run `ghatop` anywhere in a Git checkout to use its GitHub `origin`. Outside Git, press `Enter` to exit or `y` to try the demo. ghatop never initializes a repository.

Press `:` or `Ctrl+P` on the run or job list to open the command palette. Try `:find`, `:noh`, `:refresh` or `:manage`. Press `Space` then `l` to switch languages.

In the PR view, press `f` to filter by CI status. Later sessions restore your last filter and pane width. The legacy `ghatop github` command defaults to `--scope requested`.

The header counts PRs by CI status. When space permits, a separate meter below the list counts individual checks.

## Open a log from Actions

1. Enter `:runs` to list recent runs.
2. Press `/`, type `branch:main status:failure` and press `Enter` to show failures on main. Add `workflow:ci` to narrow the list by workflow name.
3. Select a run with `j` / `k` and press `Enter` to see its jobs. Select a job and press `Enter` again to read its log.

Press `Esc` to clear a filter or go back, and `?` for controls on the current screen. Use `o` to open the selected run or job on GitHub and `y` to copy its URL. If a refresh removes the selection, use `j` / `k` or click a row to select again.

On wider screens, **Started** shows how long ago each run or job began. The footer shows the selected start time in local time. **Duration** uses units such as `7m 32s`. A clock (`◷`) marks a running timer. For completed workflows, ghatop estimates duration from the start time to the last update. Job durations use start and completion times, excluding queue time. A dash (`—`) indicates missing timing data or a job that hasn't started.

Use `l` to descend from a run to jobs and then logs. Use `h` to go back one level. Wider lists include the run number, title and short SHA. A number such as `#182` is local to a workflow. Use the run ID for CLI commands.

`branch:main` matches the whole case-sensitive branch name. In `branch:feature/*`, the wildcard stops at a slash. Plain keywords use case-insensitive substring matching. Try `title:fix`, `sha:a34f812` or `#182` to match a title, SHA prefix or run number.

## Manage Actions

1. Select a run in `:runs` and press `a`. Depending on its state, you can rerun failed jobs, rerun all jobs, cancel a run or dispatch the selected workflow. For a single job, press `a` in the job list. Reruns include dependent jobs.
2. Choose with `j` / `k` and `Enter`. For a workflow that supports `workflow_dispatch`, enter a branch or tag and optional string inputs such as `{"environment":"staging"}`. Keep secrets out of these fields.
3. Review the target and press uppercase **`Y`** to confirm. Press `Esc` to back out.

These operations require Actions write access. ghatop rechecks the target before rerunning or cancelling. It never retries a write automatically. If the outcome is unknown, check GitHub before repeating the action.

On terminals with bracketed paste, paste a branch or JSON as a single line. Multiline pastes are rejected. Press `Ctrl+U` to clear the field and type `Y` directly to confirm.

## Troubleshoot a connection

Run `ghatop doctor --lang en` in the checkout, or add `--repo OWNER/REPO`. It checks Git, GitHub CLI sign-in, access to the PR list, API quotas, terminal colors, configuration, mouse settings and the optional Herdr CLI. The report omits tokens, account names, repository names and local paths. You can paste it into an issue.

If PRs fail to load, follow the on-screen hint and press `r` to retry. A missing repository can also mean that your account lacks access.

## Refresh and API quotas

Adaptive refresh is on by default. The interval is 30 seconds normally and 15 seconds when CI is running in the displayed list. After 3 minutes without input, it increases to 2 minutes. After 10 minutes it increases to 5 minutes. Polling pauses after 30 minutes. Returning from idle refreshes the visible list immediately unless GitHub is throttling requests or `SAVER` is active. In `SAVER`, press `r` to refresh before the next scheduled poll.

| Control | Action |
| --- | --- |
| `r` | Refresh now |
| `Space` then `s` | Toggle polling. In Replay, Space controls playback. |
| `:sync` / `:sync auto` | Show the current mode / restore adaptive refresh |
| `:sync 10s` / `:sync off` | Poll every 10 seconds / switch to manual refresh |

Changes apply to this session. Set [refresh defaults](configuration.md#automatic-refresh) to keep them. Start with `--refresh 10s` for a fixed interval (minimum 5 seconds) or `--refresh 0` for manual refresh. With `--watch-ci`, the header counts down to the next PR scan. Notifications continue while idle. Actions uses its own refresh schedule, so you can combine `--watch-ci 15s` with `--refresh 0` to update Actions only on demand.

Adaptive mode keeps the job list for a completed run for at least five minutes once all jobs finish. Press `r` to check for a rerun sooner. After 30 minutes of inactivity, local clocks and animations stop until your next input.

The header shows the time since the last successful refresh, e.g. `↻ 12s`. A failed refresh leaves a `!` until the next success. In Overview, Checks and Graph, a `✦` marks jobs whose status changed for three seconds.

The header shows `SYNC` for normal or fixed polling, `LIVE` for active CI, `IDLE` for slower polling, `PAUSED` for inactivity, `MANUAL` for manual updates and `WATCH` for CI notifications. In adaptive mode, a REST or GraphQL quota at or below 10% triggers `SAVER`, which polls at most once every five minutes.

Enter `:api` to see remaining REST and GraphQL quotas, local reset times and the sample time. On wide screens the header shows the lower remaining percentage, with `!` at 10% or less. ghatop samples quotas after a successful list fetch at most once every five minutes. In the popup, press `r` for a fresh sample or `Esc` to return. The demo uses sample values.

## Polling, rate limits and saved display settings

The header shows the current polling state. On wide terminals, the `SYNC` bar counts down to the next poll.

| State | What happens |
| --- | --- |
| `FETCH` | ghatop is fetching a list. You can browse the last successful results. |
| `RETRY` | After a failed poll, the interval doubles up to five minutes. Longer configured intervals stay unchanged. Press `r` to retry immediately. A successful refresh restores your interval. |
| `LIMIT` | GitHub has throttled requests. Automatic refreshes, manual refreshes and new detail requests pause until the displayed countdown ends. |

If a detail request times out or encounters a temporary connection or server error, ghatop retries once after three seconds while the page remains visible. Press `r` to retry immediately. This retry excludes authentication and permission failures.

When available, ghatop uses GitHub’s retry or reset time. If the CLI reports an exhausted primary quota without a reset time, ghatop checks the quota once. If the deadline is still unknown, the pause starts at one minute and doubles on repeated limits, up to 15 minutes. With polling disabled, press `r` after the pause.

Actions and Jobs skip background PR polling unless CI notifications are enabled. Reading a repository job log also stops list polling unless watching CI.

Each PR poll checks CI for all PRs in scope. For unchanged PRs, ghatop reuses labels, assignees, diff statistics and other details. New or updated PRs may require an extra fetch. Pressing `r` fetches all details, as does the first poll at least five minutes after the last full refresh.

On exit, ghatop saves filter and pane width changes per repository under `$XDG_STATE_HOME/ghatop/views` (default `~/.local/state/ghatop/views`). The demo ignores these settings.
