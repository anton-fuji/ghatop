<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop mascot">
</p>

<h1 align="center">ghatop</h1>

<p align="center">
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status on main"></a>
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml/badge.svg?branch=main" alt="Security checks on main"></a>
  <a href="docs/development.md"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fanton-fuji%2Fghatop%2Fcoverage-badge%2Fcoverage.json" alt="Test coverage"></a>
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
  <a href="#documentation">Docs</a>
</p>

<p align="center">
  <a href="assets/ghatop-demo.gif"><img src="assets/ghatop-demo.gif" width="100%" alt="ghatop demo tracing a failed integration test on PR #128 through the dependency graph and job log, comparing eight runs, and replaying the workflow."></a>
</p>

## Features

- **Investigate failures.** Jump to an error, open the source line in your editor, or compare the log with the last successful run.
- **Explore workflows.** Trace dependencies, replay parallel jobs, and spot inconsistent results across the last eight completed runs.
- **Share CI context.** Copy a failure report or send new PR failures to a trusted program. You choose what to share.

## Install

[![Homebrew](https://img.shields.io/badge/Homebrew-292E36?style=flat-square&logo=homebrew&logoColor=FBB040)](#homebrew)
[![Go](https://img.shields.io/badge/Go-292E36?style=flat-square&logo=go&logoColor=5AD6EF)](#go)
[![Nix](https://img.shields.io/badge/Nix-292E36?style=flat-square&logo=nixos&logoColor=9CBFF5)](#nix)
[![GitHub Releases](https://img.shields.io/badge/GitHub%20Releases-292E36?style=flat-square&logo=github&logoColor=white)](#github-releases)

### Homebrew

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

1. From the [latest release](https://github.com/anton-fuji/ghatop/releases/latest), download `checksums.txt` and the archive for your OS (`darwin` for macOS or `linux`) and CPU (`arm64` or `amd64`).
2. Verify the archive’s SHA-256 against `checksums.txt`.
3. Extract the archive and place `ghatop` in a directory on your `PATH`.

## Usage

Run this from anywhere in your Git repository, including subdirectories.

```sh
ghatop
```

ghatop detects the GitHub repository from your `origin` remote.

> [!NOTE]
> If you haven't signed in with the GitHub CLI (`gh`) yet, run `gh auth login` first.

### Manage Actions

ghatop opens Actions with the latest 30 runs, including pushes and scheduled workflows. Press `Tab` or enter `:prs` to switch to pull requests. Enter `:runs` to return to Actions. To start on pull requests, run `ghatop prs`.

1. Press `/`, enter `branch:main status:failure`, and press `Enter` to find failures on main.
2. Select a run with `j` or `k`. Press `Enter` to see its jobs, then select a job and press `Enter` again to read its log.
3. To rerun a job, press `Esc` to return to the job list and press `a`. Review the target before confirming with uppercase `Y`. Press `Esc` to cancel.

> [!IMPORTANT]
> Rerunning a job also reruns jobs that depend on it. You need Actions write access to rerun jobs.

See the [Actions guide](docs/actions.md) for cancellation, manual dispatch and connection troubleshooting.

## Keys

<details>
<summary>Try the keys in the offline demo</summary>

Try the demo without signing in to GitHub. On the first PR, press `4` then `Enter` to inspect the failed job. Press `gd` to compare it with the last successful run.

```sh
ghatop demo --lang en
```

</details>

| Keys | Action |
| --- | --- |
| `j` / `k` · `gg` / `G` | Move down or up · jump to the first or last row |
| `:` / `Ctrl+P` | Open the command palette for the current view |
| `1` / `2` / `3` / `4` | PR overview, conversation, diff, checks |
| `gw` / `gr` | Open the dependency graph or replay a run |
| `gh` / `ga` | Compare CI history or open Flaky Radar |
| `]e` / `[e` | Jump to the next or previous error in a log |
| `gd` / `gf` | Compare logs or open the source from a failed PR job |
| `?` / `Esc` / `q` | Show help, go back, quit |

Press `?` for help on the current screen. See the [PR review guide](docs/review.md) for mouse controls, log search and replay.

## Use with agents and scripts

Open a failed job log and run `:context`. Review the JSON and press `y` to copy it. The report can include the failed step, source location and a successful run for comparison. It excludes raw log lines. Remove sensitive details before sharing.

For scripts and agents, list failed jobs without opening the TUI.

```sh
ghatop failures --json
```

Try the [Codex](examples/agents/codex.md) and [Claude Code](examples/agents/claude-code.md) prompts with [sample data](examples/agent-command/failure.json). To forward new PR failures automatically, [connect a trusted executable](docs/agents.md#forward-new-pr-failures-to-an-agent) with `--agent-command`.

## Documentation

| Guide | Topics |
| --- | --- |
| [Actions](docs/actions.md) | Runs, jobs, write operations, API limits and troubleshooting |
| [PR review](docs/review.md) | Keys, mouse controls, logs, history and replay |
| [AI agents](docs/agents.md) | JSON reports, notifications, retries and optional [Herdr support](docs/integrations/herdr.md) |
| [Keybindings](docs/configuration.md#keybindings) | Vim counts and custom keys |
| [CLI](docs/cli.md) | Run JSON, failed logs and pipes with jq, fzf and less |
| [Configuration](docs/configuration.md) | Language, themes and PR overview fields |
| [Development](docs/development.md) | Tests, benchmarks and project layout |

## Contributing

Issues and pull requests are welcome in English or Japanese.

[Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [Security policy](SECURITY.md) · [Release process](RELEASING.md)

## License

ghatop is available under the [MIT License](LICENSE).

<p align="center"><a href="assets/ghatop-log-mono.png">Monochrome mascot</a></p>
