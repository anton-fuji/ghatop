# ghatop

<img src="assets/ghatop-log.png" width="176" height="176" alt="ghatop mascot with a two-tip antenna / 二股アンテナの ghatop マスコット">

[English](#english) · [日本語](#日本語)

[Monochrome mascot / モノクロ版](assets/ghatop-log-mono.png)

## English

ghatop is a terminal UI for GitHub Actions and pull requests. Inspect failing jobs and their dependencies, read PR discussions and diffs, and send CI failures to a Codex session in Herdr.

### Quick start

Build from source with Go 1.27.5 or newer on macOS or Linux. The demo uses sample data and needs no GitHub sign-in.

```sh
git clone https://github.com/anton-fuji/ghatop.git
cd ghatop
go run ./cmd/ghatop demo --lang en
```

In the demo, press `4` for checks, then `gw` for the workflow graph. Press `?` for the keyboard help popup. Without a theme configuration, ghatop uses your terminal's colors and background, including transparency. Use `--theme dark` for the built-in dark theme.

### Custom colors / 配色のカスタマイズ

ghatop reads `$XDG_CONFIG_HOME/ghatop/config.yaml` at startup, or `~/.config/ghatop/config.yaml` when `XDG_CONFIG_HOME` is unset. Put your settings under `theme`.

```yaml
theme:
  file: tokyonight.yaml
  colors:
    active_tab_foreground: cyan
```

`theme.file` is optional. Relative paths resolve from the directory containing `config.yaml`. A standalone theme file has `base` and `colors` at the top level:

```yaml
base: dark
colors:
  selection_background: 236
  popup_background: default
  failure: bright-red
  dependency_line: "#708b9d"
```

Settings in `config.yaml` override the referenced file. `base` defaults to `terminal`, and `--theme` can override it at launch. `--theme-file ./theme.yaml` selects a standalone theme for that invocation and skips the configured theme.

Colors accept `default`, the ANSI names from `black` to `white` (including `bright-` variants), palette indices `0`–`255`, or quoted hex colors. Hex colors use the nearest 256-color entry on terminals without truecolor.

Available roles: `foreground`, `background`, `muted`, `accent`, `panel_background`, `popup_background`, `border`, `active_background`, `selection_background`, `active_tab_background`, `active_tab_foreground`, `success`, `failure`, `pending`, `dependency_line`, `diff_added`, and `diff_removed`.

起動時に `~/.config/ghatop/config.yaml` を読み込みます。`XDG_CONFIG_HOME` が設定されている場合は、その配下の `ghatop/config.yaml` を使います。`theme.colors` に変更点を書けます。`theme.file` で配色ファイルを指定した場合、相対パスは `config.yaml` を基準に解決し、`theme.colors` を重ねます。`--theme-file` を使うと、その起動だけ指定した配色ファイルを読み込みます。


### Connect to GitHub

Install the GitHub CLI (`gh`) and sign in with `gh auth login`.

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang en
```

GitHub mode fetches up to 20 open PRs with a review requested from you. Add `--scope all` to include other open PRs within the same limit. The list initially shows PRs with failed checks. Press `f` to change that filter or `r` to refresh.

In Checks, failed jobs appear first. The workflow graph shows job dependencies when ghatop can load the workflow definition. The CI Booth summarizes failed and skipped jobs from the loaded results.

### Send CI failures to Codex

Run `hc ls` in Herdr to find the Codex session name or terminal address, then pass it to `--agent`.

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang en --agent SESSION
```

Press `Space` then `c`, or run `:ci-send`, to send failures from the selected PR. In Checks, the report is limited to the selected workflow run. The report includes the PR number, job details, and GitHub Actions links when available.

Add `--watch-ci 30s` to report new failures while ghatop is open. The first successful fetch establishes the baseline. The minimum interval is 15 seconds. ghatop avoids sending duplicates during the watch and retries delivery when the destination is busy.

### Keys

| Key | Action |
| --- | --- |
| `h` / `l`, `j` / `k` | Switch between list and detail, move or scroll |
| `gg` / `G` | Jump to the top or bottom |
| `1` / `2` / `3` / `4` | Overview / conversation / diff / checks |
| `[` / `]` | Switch files or workflow runs |
| `gw` / `Space` then `b` | Open the workflow graph / CI Booth |
| `/`, `n` / `N` | Find a PR and move between matches |
| `:` / `Ctrl+P` | Open the command palette |
| `Space` then `l` | Switch between Japanese and English |
| `?` / `q` | Open help / quit |

### Customize the view

Press `Space` then `a` and try “add reviewers” or “hide URL” in the offline editor. The optional `--ai codex` mode uses a signed-in Codex CLI to propose layout changes. It passes your request, the focused pane, and the current layout settings to Codex. Press `Ctrl+S` or run `:w` to save the view to `.tui/review.json`. Reopen it with `go run ./cmd/ghatop open .tui/review.json`.

### Development

Run `go test ./...` and `go vet ./...` from the repository root. The `screen` package provides the canvas and renderer, `review` handles data sources, and `reviewui` runs the interactive UI.

## 日本語

ghatop は GitHub Actions とプルリクエスト（PR）をターミナルで確認するツールです。失敗したジョブとその依存関係を調べたり、PR のコメントや差分を読んだりできます。CI の失敗は Herdr で開いている Codex セッションに送れます。

### デモを起動する

macOS または Linux と Go 1.27.5 以降が必要です。デモはサンプルデータで動くので、GitHub に接続せずに試せます。

```sh
git clone https://github.com/anton-fuji/ghatop.git
cd ghatop
go run ./cmd/ghatop demo --lang ja
```

`4` でチェック結果、`gw` でワークフロー図、`?` でヘルプを開けます。

既定のテーマはターミナルの配色と背景を引き継ぐため、透過の設定もそのまま反映されます。固定のダークテーマを使うには `--theme dark` を指定します。

### GitHub に接続する

GitHub CLI（`gh`）をインストールし、`gh auth login` でログインします。

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang ja
```

既定では、自分にレビュー依頼が届いているオープンな PR を最大20件取得します。`--scope all` を付けると、レビュー依頼の有無にかかわらず最大20件を取得します。

起動直後の一覧には、取得した PR のうちチェックが失敗したものが並びます。`f` で絞り込みを変更でき、`r` で最新の結果を取得できます。

チェック画面では失敗したジョブが先頭に並びます。ワークフロー定義を取得できれば、図でジョブの依存関係を確認できます。

CI 実況席では、取得したチェック結果から失敗したジョブとスキップされたジョブをまとめて確認できます。

### CI の失敗を Codex に送る

Herdr で `hc ls` を実行し、Codex セッション名または端末アドレスを確認して `--agent` に指定します。

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang ja --agent SESSION
```

`Space` に続けて `c` を押すか `:ci-send` を実行すると、選択中の PR で失敗したジョブを送れます。チェック画面では選択中のワークフローの実行だけが対象です。送る内容は PR 番号とジョブ情報で、取得できた場合は GitHub Actions のリンクも含みます。

`--watch-ci 30s` を付けると、起動中は最初に取得できた結果を基準にして、新しく検出した失敗だけを送ります。監視間隔は最短15秒です。監視中の重複送信を防ぎ、宛先が作業中なら送信を再試行します。

### キー操作

| キー | 操作 |
| --- | --- |
| `h` / `l`、`j` / `k` | 一覧と詳細を切り替える、項目を選ぶ・スクロールする |
| `gg` / `G` | 先頭・末尾へ移動 |
| `1` / `2` / `3` / `4` | 概要・会話・差分・チェック |
| `[` / `]` | ファイルやワークフローの実行を切り替える |
| `gw` / `Space` → `b` | ワークフロー図・CI 実況席を開く |
| `/`、`n` / `N` | PR を検索し、次または前の検索結果に移動 |
| `:` / `Ctrl+P` | コマンドパレットを開く |
| `Space` → `l` | 日本語と英語を切り替え |
| `?` / `q` | ヘルプを開く・終了する |

### 表示項目を変える

`Space` に続けて `a` を押すと編集欄が開きます。「担当者も出して」や「URL を非表示」などの入力はオフラインで試せます。

`--ai codex` を指定した場合は、入力した依頼、選択中のペイン、現在の表示設定をログイン済みの Codex CLI に渡し、変更の提案を受け取ります。

`Ctrl+S` または `:w` で `.tui/review.json` に設定を保存できます。開き直すには `go run ./cmd/ghatop open .tui/review.json` を実行します。

### 開発

リポジトリのルートで `go test ./...` と `go vet ./...` を実行します。`screen` は描画を、`review` はデータの取得を、`reviewui` は TUI の操作と表示を担当します。
