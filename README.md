<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop mascot">
</p>

<h1 align="center">ghatop</h1>

<p align="center">GitHub Actions and pull requests in your terminal.</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#日本語">日本語</a> ·
  <a href="#theme-reference">Themes</a>
</p>

## Quick start

Requires Go 1.27.5 or newer on macOS or Linux. The demo uses sample data and needs no GitHub sign-in.

```sh
git clone https://github.com/anton-fuji/ghatop.git
cd ghatop
go run ./cmd/ghatop demo --lang en
```

Press `4` for checks, then `gw` to open the workflow graph. Press `?` for keyboard help.

### Connect to GitHub

Install the GitHub CLI (`gh`) and sign in with `gh auth login`.

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang en
```

ghatop loads up to 20 open PRs with a review requested from you. Use `--scope all` to include other open PRs within the same limit. The list initially shows PRs with failed checks. Press `f` to change the filter and `r` to refresh.

The Checks tab puts failed jobs first and shows their dependencies when the workflow definition is available. Open the CI Booth with `Space` then `b` for a rundown of failed and skipped jobs. Use the Conversation and Files tabs to read the PR discussion and diff.

### Send CI failures to Codex

Run `hc ls` in Herdr to find the name or terminal address of a Codex session.

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang en --agent SESSION
```

Press `Space` then `c`, or run `:ci-send`, to send job details and available links for the selected PR. In Checks, this sends failures from the selected run. Add `--watch-ci 30s` to send new failures after the first successful fetch while ghatop is open. The minimum interval is 15 seconds. ghatop avoids duplicate reports during that watch and retries when the destination is busy.

### Keys

| Key | Action |
| --- | --- |
| `h` / `l` | Focus the PR list or the details |
| `j` / `k`, `gg` / `G` | Move or scroll, jump to the top or bottom |
| `1` / `2` / `3` / `4` | Overview / conversation / diff / checks |
| `[` / `]` | Switch files or workflow runs |
| `gw` / `Space b` | Workflow graph / CI Booth |
| `/`, `n` / `N` | Find a PR and move between matches |
| `:` / `Ctrl+P` | Command palette |
| `Space l` | Switch Japanese and English |
| `?` / `q` | Keyboard help / quit |

### Appearance and saved views

The default theme inherits your terminal colors and background, including transparency. Use `--theme dark` for the built-in dark theme, or see the [theme reference](#theme-reference) for YAML configuration.

Press `Space` then `a` and try “add reviewers” in the offline editor. With `--ai codex`, a signed-in Codex CLI receives your request, the focused pane, and the current layout settings. Save the view with `Ctrl+S` or `:w` and reopen it with `go run ./cmd/ghatop open .tui/review.json`.

## 日本語

ghatop は GitHub Actions とプルリクエスト（PR）をターミナルで確認するツールです。失敗したジョブの依存関係や PR の差分を調べ、CI の失敗を Herdr の Codex セッションに送れます。

### デモの起動

macOS または Linux と Go 1.27.5 以降が必要です。デモはサンプルデータで動くため、GitHub へのログインは不要です。

```sh
git clone https://github.com/anton-fuji/ghatop.git
cd ghatop
go run ./cmd/ghatop demo --lang ja
```

`4` でチェック結果を表示し、`gw` でワークフロー図を開きます。キー操作は `?` で確認できます。

### GitHub に接続する

GitHub CLI（`gh`）をインストールし、`gh auth login` でログインします。

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang ja
```

取得するのは、自分にレビュー依頼が届いたオープンな PR です。上限は20件で、`--scope all` を付けるとレビュー依頼の有無にかかわらず取得します。

起動時の一覧にはチェックが失敗した PR が並びます。`f` で絞り込み、`r` で再取得できます。

チェックタブは失敗したジョブから確認できる並びです。ワークフロー定義を取得できれば、図でジョブの依存関係をたどれます。

`Space` に続けて `b` を押すと、CI 実況席で失敗やスキップの概要を読めます。PR のコメントは会話タブ、パッチは差分タブで確認できます。

### CI の失敗を Codex に送る

Herdr で `hc ls` を実行し、Codex セッション名か端末アドレスを確認します。

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang ja --agent SESSION
```

`Space` に続けて `c` を押すか `:ci-send` を実行すると、選択中の PR で失敗したジョブの情報と、取得できたリンクを送れます。チェック画面から送る場合は選択中の実行だけが対象です。

`--watch-ci 30s` を付けると、ghatop の起動中は最初に取得できた結果を基準に、新しい失敗だけを送ります。監視間隔は最短15秒です。重複送信を防ぎ、宛先が作業中なら送信を再試行します。

### キー操作

| キー | 操作 |
| --- | --- |
| `h` / `l` | PR 一覧と詳細を切り替える |
| `j` / `k`、`gg` / `G` | 移動・スクロール、先頭・末尾に移動 |
| `1` / `2` / `3` / `4` | 概要・会話・差分・チェック |
| `[` / `]` | ファイルやワークフローの実行を切り替える |
| `gw` / `Space b` | ワークフロー図・CI 実況席 |
| `/`、`n` / `N` | PR を検索し、次または前の結果に移動 |
| `:` / `Ctrl+P` | コマンドパレット |
| `Space l` | 日本語と英語を切り替える |
| `?` / `q` | キー操作のヘルプ・終了 |

### 配色と表示設定

既定のテーマは透過を含めてターミナルの配色と背景を引き継ぎます。固定のダークテーマを使うには `--theme dark` を指定します。色を個別に変える方法は [配色リファレンス](#theme-reference) を参照してください。

`Space` に続けて `a` を押すと、オフラインの編集欄で「担当者も出して」などの指示を試せます。`--ai codex` を指定した場合は、入力した依頼、選択中のペイン、現在の表示設定をログイン済みの Codex CLI に渡します。

`Ctrl+S` または `:w` で表示設定を保存し、`go run ./cmd/ghatop open .tui/review.json` で開き直せます。

## Theme reference

ghatop reads `$XDG_CONFIG_HOME/ghatop/config.yaml`, defaulting to `~/.config/ghatop/config.yaml`. Set just the color roles you want to change.

起動時に `$XDG_CONFIG_HOME/ghatop/config.yaml` を読み込みます。既定の場所は `~/.config/ghatop/config.yaml` です。`theme.colors` に変えたい色を指定します。

```yaml
theme:
  base: terminal
  colors:
    active_tab_foreground: cyan
    selection_background: 236
    failure: bright-red
    dependency_line: "#708b9d"
```

### Theme loading

- A standalone theme uses top-level `base` and `colors`. Reference it with `theme.file` in `config.yaml`. Relative paths start in the directory containing `config.yaml`, and inline settings override the referenced file.
- `--theme-file ./theme.yaml` uses the standalone file for that invocation and skips the configured theme. `--theme` overrides the base theme.
- Config values accept `default`, ANSI names such as `cyan` and `bright-red`, indices `0`–`255`, and quoted hex colors. Hex colors fall back to the nearest indexed color when truecolor is unavailable.

### 配色ファイルの読み込み

- 単体の配色ファイルでは `base` と `colors` を最上位に置きます。`theme.file` に相対パスを書く場合の基準は `config.yaml` のあるディレクトリです。両方に同じ項目があれば `config.yaml` の設定が優先されます。
- `--theme-file ./theme.yaml` を指定すると、その起動に限り指定した配色ファイルを使います。`--theme` でベーステーマを上書きできます。
- 値には `default`、`cyan` や `bright-red` などの ANSI 色名、`0`〜`255` の番号、引用符で囲んだ16進色を指定できます。端末が True Color に対応していない場合は、最も近い256色パレットの色を使います。

**Color roles / 設定できる色**

| Surface | Roles |
| --- | --- |
| Text and accents / 文字・強調 | `foreground`, `muted`, `accent`, `border` |
| Backgrounds / 背景 | `background`, `panel_background`, `popup_background`, `active_background`, `selection_background` |
| Active tab / 選択中のタブ | `active_tab_foreground`, `active_tab_background` |
| CI and diffs / CI・差分 | `success`, `failure`, `pending`, `dependency_line`, `diff_added`, `diff_removed` |

## Development / 開発

```sh
go test ./...
go vet ./...
```

`screen` handles rendering, `review` handles data, and `reviewui` runs the TUI.

`screen` は描画、`review` はデータ取得、`reviewui` は TUI の操作と表示を担当します。

## License / ライセンス

ghatop is available under the [MIT License](LICENSE).

ghatop には [MIT ライセンス](LICENSE)が適用されます。

<p align="center"><a href="assets/ghatop-log-mono.png">Monochrome mascot / モノクロ版</a></p>
