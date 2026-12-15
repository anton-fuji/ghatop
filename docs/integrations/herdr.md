# Send CI failures to Codex with Herdr

[日本語](herdr.ja.md) · [Back to ghatop](../../README.md#use-with-agents-and-scripts)

This optional integration requires Herdr and its `hc` CLI. Sign in with `gh auth login` and start a Codex session in Herdr.

## Choose a session

Ask Codex to diagnose a failure and suggest a next step. ghatop does not edit or push code.

The example below fetches PRs that need your review. Use `--scope all` for all open PRs.

Run `hc ls` in Herdr. Replace `SESSION` with the name or terminal address of the Codex session.

```sh
ghatop --scope requested --repo OWNER/REPO --lang en --agent SESSION
```

Press `Space` then `c`, or run `:ci-send`, to send failed job details and available links.

## Route failures by worktree

Run this in the checkout whose GitHub `origin` you want to monitor.

```sh
ghatop prs --agent auto --watch-ci 30s
```

ghatop matches the PR branch to a local Git worktree and looks for exactly one live Herdr Codex session in that directory or a subdirectory. It skips forks, detached checkouts and ambiguous matches.

It checks the destination again before sending. A busy session can receive a retry. A different session cannot take over a pending report automatically.

Omit `--watch-ci` to inspect the matches and send manually. The list and Overview show the session address and delivery status.

See [notification settings](../agents.md#report-new-failures-automatically) for polling, retries and saved state.
