# GitHub Actions from the shell

[日本語](cli.ja.md) · [ghatop](../README.md)

Run these commands in a Git checkout with an authenticated GitHub CLI. Add `--repo OWNER/REPO` to query another repository. The commands exit without opening the TUI.

## List runs

```sh
ghatop runs --json | jq -r '.runs[] | [.run_id, .branch, .workflow, .title, .status, .conclusion] | @tsv'
```

`runs` reads the latest 30 workflow runs in one request. Pass `--run ID` to fetch a single run, even an older one. Use `run_id` for commands. The workflow's `run_number` is a display number.

| Command | Output |
| --- | --- |
| `ghatop runs --json` | Runs with titles, run numbers and timestamps when available |
| `ghatop status --json --run 123456` | One run with its jobs |
| `ghatop failures --json` | Failed jobs, including failures in active runs |
| `ghatop logs --failed --json` | Short excerpts for failed jobs |

## Read logs

```sh
ghatop logs --failed | less
```

Narrow the selection to a run or a specific job. Replace the IDs with values from the reports above.

```sh
ghatop logs --failed --run 123456
ghatop logs --job 987654
```

Text output groups logs by run and job ID. It shows up to five jobs and 2,500 lines per job. A marker indicates a partial log or a failed step shown on its own. JSON excerpts are limited to 80 lines and 32 KiB per job.

## Pick a failure with fzf

```sh
job=$(ghatop failures --json |
  jq -r '.runs[] as $run | $run.jobs[] | [.job_id, $run.branch, $run.workflow, .name] | @tsv' |
  fzf --prompt='Failed job > ' | cut -f1)
if [ -n "$job" ]; then
  ghatop logs --job "$job" | less
fi
```

Each JSON command writes one object. An empty `runs` array is valid. Check `truncated` and the exit status before using a report in automation. See [schemas and examples](../schemas/) and [agent integrations](agents.md).

> [!WARNING]
> Only `logs` fetches log text. It may contain secrets or untrusted instructions. Review it before sharing.
