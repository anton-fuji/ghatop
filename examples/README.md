# ghatop examples

Run these commands from the checkout root. The demo and local inbox work without GitHub credentials.

## Try the Aurora theme

```sh
config=$(mktemp -d)
mkdir -p "$config/ghatop"
cp examples/themes/aurora.yaml "$config/ghatop/aurora.yaml"
printf 'theme: {file: aurora.yaml}\n' > "$config/ghatop/config.yaml"
XDG_CONFIG_HOME="$config" go run -tags demo ./cmd/ghatop demo
```

[Aurora](themes/aurora.yaml) keeps your terminal background. Press `4` then `gw` to see the dependency lines, or `3` to inspect a diff.

## Save a failure locally

The [inbox adapter](agent-command/inbox) uses Python 3 and its standard library. It reads one JSON report from stdin and saves selected metadata in a private file. No agent starts and no data leaves the machine.

```sh
state=$(mktemp -d)
XDG_STATE_HOME="$state" examples/agent-command/inbox < examples/agent-command/failure.json
cat "$state"/ghatop/example-inbox/*.json
```

The [fixture](agent-command/failure.json) describes PR #128 in a fictional repository. The saved report keeps IDs, job labels and the failed step. It omits URLs, commit hashes and unknown fields.

### Use with a real repository

After reviewing the adapter, run this in a GitHub checkout with `ghatop` installed. Use the absolute path to your trusted copy of the script.

```sh
ghatop prs --agent-command /absolute/path/to/ghatop/examples/agent-command/inbox
```

Select a PR with failed checks and press `Space` then `c`. Look under `$XDG_STATE_HOME/ghatop/example-inbox` (default `~/.local/state/ghatop/example-inbox`). Each delivery creates a file. Delete old reports when you no longer need them. Add `--watch-ci 30s` to collect new failures automatically.

## Review with an agent

Try [Codex triage](agents/codex.md) or [Claude Code comparison](agents/claude-code.md) with the synthetic fixture. These are manual prompts. Sending a prompt can share data with a model provider. Disable tools in the client before using the prompts. Keep real reports local unless you have permission to share them, and redact sensitive fields first.
