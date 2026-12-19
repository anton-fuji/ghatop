# AI agents and JSON reports

[日本語](agents.ja.md) · [ghatop](../README.md)

You can use ghatop on its own or share JSON with your preferred AI agent. No agent or plugin is required to generate a report.

## Share a failed Actions job

Select a run, press `Enter`, select a failed job and press `Enter` again. Once the log loads, use `:context` and `y` to copy a report. With `--agent-command` or an explicit `--agent SESSION`, press `Space` then `c` or enter `:ci-send` to send just that job.

The report includes the run and job IDs and the failed step when available. It omits the PR number and raw logs. Worktree routing (`--agent auto`) only supports PRs. Busy retries for repository jobs last only for the current session. Automatic monitoring still covers PRs only.

## Share a PR failure

Press `Tab` from the Actions list to switch to PRs.

1. Select a PR and press `4` then `Enter` to inspect a failed job.
2. Type `:context` and press `Enter`. Review the JSON and press `y` to copy it.
3. Remove sensitive details before pasting the report into your agent. Try asking, “Which step failed, and what evidence should I check next?”

The report can include the failed step, source location, a successful run for comparison and recent results, depending on what you’ve opened. It excludes raw log lines.

Try the sample prompts for [Codex](../examples/agents/codex.md) and [Claude Code](../examples/agents/claude-code.md) with [fictional CI data](../examples/agent-command/failure.json).

Open `:timeline` to see up to 100 events from the current session, newest first. It tracks PR failures, notification outcomes, new commits and recovery.

## Read JSON without opening the TUI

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

`failures` and `logs --failed` include jobs that already failed while the workflow is still running. See the [JSON schemas and sample reports](../schemas/).

## Forward new PR failures to an agent

Replace `/path/to/adapter` with a trusted executable that reads JSON from stdin. Try the [local inbox](../examples/README.md#save-a-failure-locally) before connecting an agent.

```sh
ghatop --agent-command /path/to/adapter --watch-ci 30s
```

Omit `--watch-ci 30s` for manual delivery only. For direct delivery to a Codex session, see the optional [Herdr integration](integrations/herdr.md). Choose either `--agent-command` or `--agent`.

The executable receives no arguments and one JSON line on stdin containing `repo` and `failures`, without log text. Exit with `0` after accepting the report. Return `75` only if nothing was accepted and retrying is safe. Other nonzero exits and timeouts after launch have an unknown outcome and are never retried automatically.

## Choose what to send from a PR

In a PR view, press `Space` then `c`, or run `:ci-send`, to send failed job details and available links.

| View | What gets sent |
| --- | --- |
| List, Overview, Conversation, Files | Failed jobs on the selected PR |
| Checks, Graph, History, Radar, Replay | Failed jobs in the selected run |
| PR job log | Only the open job, including the failed step name when available |
| Log comparison | The failed job and the successful run and job IDs. Log text stays local. |

If a refresh moves the selection to another PR, manual sharing pauses. Press `Enter` to select the highlighted PR or click the intended row before sending. Automatic reporting continues independently.

## Report new failures automatically

With `--watch-ci 30s`, the first successful fetch sets a baseline. Subsequent fetches report new failures, including those still failing when you restart. The minimum interval is 15 seconds. `--watch-ci` controls PR scans for notifications. The Actions list follows `--refresh` independently, so `--refresh 0` leaves notifications enabled.

ghatop retries delivery when a session is busy. Up to four destinations can receive reports in parallel, one report at a time per destination.

After a report, ghatop watches for a new commit and passing checks while the PR remains in the loaded set. Press `f` to see recovered PRs.

## PR notifications after restart

With `--agent` or `--agent-command`, ghatop saves delivery history and queued manual reports under `$XDG_STATE_HOME/ghatop/ci` (default `~/.local/state/ghatop/ci`). State is private to the current user and scoped by repository, PR scope and destination. Only one instance can use the same state at a time. To open another view, omit the destination flag and `--watch-ci`.

After a PR or failed job has been absent for 30 days, the next successful refresh removes its history if it is still absent. Pending deliveries keep their history. If the same failure returns after removal, ghatop treats it as new.

On restart, ghatop checks pending reports against current failures, commit and destination. Reports interrupted mid-send require manual confirmation to avoid duplicates. To resend, select the failure and use `:ci-send`. The state file contains identifiers, delivery status and pending step names, without raw logs or PR descriptions.
