# ghatop

GitHub Actionsの実行状況をターミナルで確認できるGoのTUIです。PRの会話や差分を読み、失敗したCIジョブをエージェントに共有できます。

A terminal UI for GitHub Actions. Review pull requests, inspect CI, and hand failures to a coding agent.

## Quick start / 起動

Go 1.27.5+ · macOS / Linux

```sh
go run ./cmd/ghatop demo
```

- `↓` で別のPRを選び、`Tab` で詳細に移動。 `Space` → `a` を押して「ここに担当者も出して」と入力し、Enter。選択中のPRを保ったまま詳細にレビュー担当者が追加されます。
- Select another PR with `↓`, press `Tab` to focus the detail pane, then press `Space`, `a`. Enter “add reviewers here” to update the detail pane while keeping the selection.
- `Space` → `l` switches Japanese / English. `Ctrl+S` saves the view to `.tui/review.json`.

```sh
go run ./cmd/ghatop open .tui/review.json
go run ./cmd/ghatop demo --lang en --save /tmp/review.json
```

| Key | Action / 操作 |
| --- | --- |
| `?` or `:help` | Open the keyboard popup / キー操作ポップアップ。Esc または ? で閉じる |
| `:` or `Ctrl+P` | Command palette / コマンドパレット。矢印または Ctrl+N/P で選択、Tab で補完、Enter で実行 |
| `h` `j` `k` `l` | List / down / up / details · 一覧・下・上・詳細 |
| `gg` / `G` | First or last row / 先頭・末尾 |
| `Ctrl+U` / `Ctrl+D` | Half-page up or down / 半画面スクロール |
| `Ctrl+B` / `Ctrl+F` | Full-page up or down / 1画面スクロール |
| `gt` / `gT`, `1`–`4` | Next/previous tab, or jump to Overview, Conversation, Files, Checks |
| `/`, `n` / `N`, `:noh` | Find PRs, cycle matches, clear search / PR検索・結果移動・解除 |
| `Space` `a` or `:ai` | Edit view / 画面を変更 |
| `Space` `b` or `:booth` | CI Booth / CI実況席 |
| `Space` `l` or `:lang` | Switch language / 言語切り替え |
| `gw`, `[` / `]` | Toggle graph, switch file or workflow / グラフ・ファイル・実行の切り替え |
| `:w`, `:q`, `:wq` | Save, quit, save and quit / 保存・終了・保存して終了 |
| `K` | View the full PR title / PRタイトル全文 |
| `f` / `r` | CI filter / Refresh · 絞り込み・再取得 |

Arrow keys, Tab, Enter, Esc, Ctrl+S and q are also available. `Ctrl+W` followed by `h`, `l` or `w` moves between panes.
検索は読み込んだPRをCIの状態を問わず対象にします。検索を解除すると元のCIフィルターに戻ります。Search covers loaded PRs across all CI states. Clear the query to restore the CI filter.

## Codex and GitHub / 実データとAI

```sh
go run ./cmd/ghatop demo --ai codex
go run ./cmd/ghatop github --repo OWNER/REPO --ai codex
go run ./cmd/ghatop github --repo OWNER/REPO --scope all --lang en
```

日本語の説明

- デフォルトの画面編集はオフラインのデモです。「担当者も出して」「URLを非表示」「すべて表示」などのキーワードに対応します。
- `--ai codex` はログイン済みのCodex CLIを使います。入力した依頼、対象ペイン、現在のレイアウトを渡し、構造化された提案を適用します。PRデータと認証情報は画面編集の入力に含めません。
- GitHubモードにはログイン済みの `gh` が必要です。デフォルトは自分にレビュー依頼があるオープンPRで、最大20件を取得します。`--scope all` でレビュー依頼の絞り込みを解除できます。起動時と `r` キーで取得します。
- 保存ファイルに含まれるのは表示設定とデータの参照先です。AIを使わずに開き直せます。実データの再取得にはGitHub接続が必要です。

English notes

- The default editor is an offline demo with a small vocabulary. Try “add reviewers”, “hide URL”, or “show all PRs”.
- `--ai codex` uses an authenticated Codex CLI. The app submits your request, the focused pane, and the current layout. The layout prompt contains no PR records or credentials.
- GitHub mode uses an authenticated `gh` CLI. It fetches up to 20 open PRs on launch and on `r`. The default scope is PRs with a review requested from you. Use `--scope all` to include other open PRs.
- Saved views contain configuration and the data source. Reopening requires no model call. GitHub views still fetch fresh data via GitHub.

## Share CI failures / CI失敗を共有

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --agent SESSION
go run ./cmd/ghatop github --repo OWNER/REPO --agent SESSION --watch-ci 30s
```

`SESSION` は `hc ls` で確認できる Herdr のCodexセッション名または端末アドレスです。PRを選んで `Space` → `c`（または `:ci-send`）を押すと失敗したジョブを送ります。チェック画面では選択中の実行が対象です。

`--watch-ci` はTUIを開いている間に指定間隔（最短15秒）で取得します。最初の取得を基準に、新しい失敗だけを送ります。同じジョブを繰り返し送らず、宛先が作業中なら次の更新で再試行します。手動共有も、宛先が作業中ならTUIを開いている間は順番待ちに入ります。送信内容はPR番号、ジョブ・実行の情報、参照リンクです。

Use `--agent SESSION` with a Codex session name or terminal address from Herdr's `hc ls`. Press `Space` then `c` (or `:ci-send`) to share failures for the selected PR or workflow run. Add `--watch-ci 30s` to report new failures while ghatop is open, starting after the first successful refresh. The report includes job metadata and links. Busy sessions are retried on the next refresh. If Herdr cannot confirm a delivery, retry it manually if needed.

## Review a PR / PRを読む

一覧で `l` を押すと選択中のPRを開き、`h` で一覧に戻ります。番号・タイトル・作成者・レビュー・CIの状態は各タブの上部に表示されます。

Press `l` to open the selected PR and `h` to return to the list. The PR identity, author, review status, and CI status stay above the tabs.

`1` 概要、`2` 会話、`3` 変更ファイル、`4` チェック。会話ではPRの説明、コメント、提出済みレビューを表示します。差分は `[` / `]` でファイルを切り替え、矢印キーでスクロールできます。行番号の横にある `↳` は前の行の折り返しです。GitHubモードでは先頭100ファイルを読み込みます。GitHubから差分が提供されるファイルでパッチを表示します。

Use `1` Overview, `2` Conversation, `3` Files changed, and `4` Checks. Conversation shows the PR description, top-level comments, and submitted reviews. In Files changed, use `[` and `]` to select a file. GitHub mode loads the first 100 files and shows patches where GitHub provides them.

## Workflow graph / ワークフロー図

選択中のPRで `4` を押すと、実行ごとの集計とチェック一覧が開きます。失敗したジョブを先頭に、取得できた依存先を `←` で表示します。`gw` で依存関係の図を開き、`Esc` でチェック一覧に戻ります。`[` と `]` で実行を切り替え、実行名の右に `↓` が出ているときは `j` で続きを読めます。

Press `4` for run totals and checks, then `gw` for the dependency graph. Press `Esc` to return to the checks. Use `[` and `]` to switch workflow runs. On narrow terminals, each job lists its prerequisites with `↑`.

GitHubモードでは、画面を開いたときに対象のActions実行とワークフロー定義を読み込みます。定義にアクセスできない場合も、取得できたチェック結果は表示します。マトリクスのチェック名をジョブに対応付けられる場合は、ジョブに集約します。

GitHub mode fetches the Actions run and its workflow definition on demand. If the definition is unavailable, the view still shows the reported checks. Matrix results are grouped when their names match the declared job.

### CI実況席 / CI Booth

`Space` → `b` で実況席を開きます。失敗したジョブとスキップされたジョブを冒頭に表示し、`j` / `k` で実況全文を読み進められます。依存先が失敗して後続ジョブがスキップされた場合は、両方のジョブを表示します。判明している状態を使うため、モデル呼び出しは発生しません。

Press `Space`, then `b`, to open the booth. Key job outcomes come first, followed by commentary you can scroll with `j`/`k`. When a skipped job directly depends on a failed job, the booth calls out both. It uses the loaded job states and makes no model calls.

## Go API

`screen` provides a cell canvas and a renderer that emits changed rows. An application supplies its own event loop and can build custom components by drawing on the same canvas. `screen.New` accepts a custom character width function. The default policy handles common Japanese text and emoji sequences and uses a fixed width convention for ambiguous characters.

The PR review model and adapters live in `review`. A Go host can run `reviewui.Run` and register a named data source in `reviewui.Options.Sources`. The screen package uses the Go standard library. The GitHub Actions adapter uses `go.yaml.in/yaml/v3` to read workflow definitions. Codex proposals are validated before updates enter the renderer.
