<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop のマスコット">
</p>

<h1 align="center">ghatop</h1>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/anton-fuji/ghatop?logo=go&amp;logoColor=white&amp;label=Go%20%E2%89%A5" alt="Go の最低バージョン"></a>
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml/badge.svg?branch=main" alt="main ブランチの CI"></a>
  <a href="#開発"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fanton-fuji%2Fghatop%2Fcoverage-badge%2Fcoverage.json" alt="テストカバレッジ"></a>
  <a href="#デモの起動"><img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-555" alt="macOS / Linux"></a>
  <a href="https://github.com/anton-fuji/ghatop/commits/main/"><img src="https://img.shields.io/github/last-commit/anton-fuji/ghatop" alt="最終コミット"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT ライセンス"></a>
</p>

<p align="center">GitHub Actions とプルリクエストをターミナルで。</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="#配色リファレンス">配色設定</a>
</p>

失敗したジョブの依存関係やプルリクエスト（PR）の差分を調べ、CI の失敗を Herdr の Codex セッションに送れます。

## デモの起動

macOS または Linux と Go 1.27.5 以降が必要です。デモはサンプルデータで動くため、GitHub へのログインは不要です。

```sh
git clone https://github.com/anton-fuji/ghatop.git
cd ghatop
go run ./cmd/ghatop demo --lang ja
```

`4` でチェック結果を表示し、`gw` でワークフロー図を開きます。キー操作は `?` で確認できます。

## GitHub に接続する

GitHub CLI（`gh`）をインストールし、`gh auth login` でログインします。

ghatop のソースディレクトリで `go install ./cmd/ghatop` を実行し、Go の実行ファイルの配置先を `PATH` に追加します。

```sh
ghatop
```

Git リポジトリ内で `ghatop` を起動すると、GitHub を指す `origin` を使い、ページを順にたどってオープンな PR をすべて取得します。Git リポジトリの外ではデモが開きます。対象を明示する場合や、自分へのレビュー依頼に絞る場合は `github` サブコマンドを使います。

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang ja
```

`github` に `--scope all` を付けると、レビュー依頼の有無にかかわらず、オープンな PR をすべて取得します。起動時の一覧にはチェックが失敗した PR が並び、絞り込みで非表示になった取得済みの PR があれば件数を表示します。`f` で絞り込みを切り替えられます。

GitHub の画面は30秒ごとに更新します。`ghatop github` に `--refresh 10s` を付けると間隔を変更でき、最短は5秒です。`--refresh 0` で自動更新を停止し、`r` でその場で再取得できます。エージェントへの自動共有には `--watch-ci` を使います。

チェックタブは失敗したジョブから確認できる並びです。ワークフロー定義を取得できれば、図でジョブの依存関係をたどれます。

`Space` に続けて `b` を押すと、CI 実況席で失敗やスキップの概要を読めます。PR のコメントは会話タブ、パッチは差分タブで確認できます。

チェック一覧や依存図では `{` と `}` で失敗ジョブを選び、Enter でログを開けます。失敗したステップを特定できた場合は、その箇所から表示します。`/` で検索、`n` と `N` で次または前の一致行に移動し、Esc で元の画面に戻ります。マトリクスジョブで複数の実行が失敗した場合は `[` と `]` でログを切り替えられます。

## CI の流れを再生する

`gr` または `:replay` で、各ジョブの開始時刻や終了時刻、並行して動いていた区間を確認できます。選択した GitHub Actions の実行をリトライしている場合は、最後の試行を表示します。デモではサンプルの時刻を使います。再生時間は最長30秒です。再生してもワークフローは再実行されません。

| 操作 | 動作 |
| --- | --- |
| `Space` | 再生・一時停止 |
| `h` / `l` | 少し戻る・進む |
| `gg` / `G` | 先頭・末尾へ移動 |
| `j` / `k` | ジョブを上下にスクロール |
| `[` / `]` | 実行を切り替える |
| `Esc` | チェック結果に戻る |

再生バーのクリックやドラッグでも時刻を移動できます。再生画面では `Space` を再生と一時停止に使うため、CI の失敗を手動で共有するには `:ci-send` を使います。

## CI の失敗を Codex に送る

Herdr で `hc ls` を実行し、Codex セッション名か端末アドレスを確認します。

```sh
go run ./cmd/ghatop github --repo OWNER/REPO --lang ja --agent SESSION
```

`Space` に続けて `c` を押すか `:ci-send` を実行すると、選択中の PR で失敗したジョブの情報と、取得できたリンクを送れます。チェック画面から送る場合は選択中の実行だけが対象です。

ログ画面で `Space` に続けて `c` を押すと、開いているジョブだけを共有します。失敗したステップ名が分かる場合は、その名前も送ります。

`--watch-ci 30s` を付けると、初回の取得結果を基準に、新たに発生した失敗を送ります。停止中に発生し、再起動後も続いている失敗も対象です。更新間隔は最短15秒です。同時に最大4つの宛先に送信でき、同じ宛先には1件ずつ送ります。宛先が作業中の場合は再試行します。

### 再起動後の通知

`--agent` を指定すると、送信履歴と手動送信の待ち行列を `$XDG_STATE_HOME/ghatop/ci` に保存します。既定の保存先は `~/.local/state/ghatop/ci` です。リポジトリ、PR の取得範囲、送信先の指定が同じ場合は、同時に1つのプロセスだけがこの状態を使えます。別画面で閲覧する場合は `--agent` を外してください。

再起動時に、失敗したジョブ、コミット、宛先を確認してから再試行します。送信途中で終了し、相手に届いたか分からない場合は、重複を避けるため自動では再送しません。必要なら対象を選び、`:ci-send` で再送してください。保存するのは識別子、送信状況、送信待ちのステップ名などです。ログ本文や PR の説明は保存しません。

### worktree ごとに送信先を切り替える

監視したい GitHub リポジトリを `origin` に設定した作業ディレクトリで起動します。

```sh
ghatop github --scope all --agent auto --watch-ci 30s
```

ghatop は PR のブランチに対応する Git worktree を探します。そのディレクトリか配下で稼働中の Herdr の Codex セッションが1つだけなら、そこに失敗を送ります。フォークからの PR やブランチをチェックアウトしていない worktree、候補が複数ある場合は対象外です。送信直前にも宛先を確認し、作業中なら再試行します。再試行を待つ間に宛先が変わっても、新しいセッションには自動転送しません。

`--watch-ci` を省くと、宛先を確認してから手動で送れます。PR 一覧と概要にはセッションのアドレスと送信状況が表示されます。共有後は、取得対象の PR に新しいコミットが届いたことや CI の復旧も確認できます。成功した PR が絞り込みで隠れたら `f` で全件表示に切り替えてください。Codex に依頼するのは原因の調査と対応案の提示です。ghatop がコードを変更したり push したりすることはありません。

## キー操作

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

## マウス操作

ターミナルで文字を選択したい場合は、`ghatop --mouse=false` で起動します。常に無効にするには、`config.yaml` の最上位に `mouse: false` を追加してください。起動時の指定を優先するので、`ghatop demo --mouse=true` でその回だけ有効にできます。

SGR マウス入力に対応したターミナルでは、PR をクリックすると選択でき、ダブルクリックすると詳細が開きます。タブの切り替えはクリックで行えます。概要、チェック結果、ワークフロー図で失敗したジョブをダブルクリックすると、ログが開きます。

ホイールでポインターの下にあるペインをスクロールできます。左右の境界をドラッグすると、アプリを終了するまで幅を変更できます。ヘルプやコマンドパレットは枠の外をクリックすると閉じます。コマンドはクリックで選択し、`Enter` で実行します。

## 配色と表示設定

既定のテーマは透過を含めてターミナルの配色と背景を引き継ぎます。固定のダークテーマを使うには `--theme dark` を指定します。色を個別に変える方法は [配色リファレンス](#配色リファレンス) を参照してください。

`Space` に続けて `a` を押すと、オフラインの編集欄で「担当者も出して」などの指示を試せます。`--ai codex` を指定した場合は、入力した依頼、選択中のペイン、現在の表示設定をログイン済みの Codex CLI に渡します。

`Ctrl+S` または `:w` で表示設定を保存し、`go run ./cmd/ghatop open .tui/review.json` で開き直せます。

## 配色リファレンス

起動時に `~/.config/ghatop/config.yaml` を読み込みます。`XDG_CONFIG_HOME` に絶対パスを指定している場合は、その配下の `ghatop/config.yaml` を使います。`theme.colors` に変えたい色を指定します。

```yaml
theme:
  base: terminal
  colors:
    active_tab_foreground: cyan
    selection_background: 236
    failure: bright-red
    dependency_line: "#708b9d"
```

### 配色ファイルの読み込み

- 単体の配色ファイルでは `base` と `colors` を最上位に置きます。`theme.file` に相対パスを書く場合の基準は `config.yaml` のあるディレクトリです。両方に同じ項目があれば `config.yaml` の設定が優先されます。
- `--theme-file ./theme.yaml` を指定すると、その起動に限り指定した配色ファイルを使います。`--theme` でベーステーマを上書きできます。
- 値には `default`、`cyan` や `bright-red` などの ANSI 色名、`0`〜`255` の番号、引用符で囲んだ16進色を指定できます。端末が True Color に対応していない場合は、最も近い256色パレットの色を使います。

### 設定できる色

| 用途 | 設定項目 |
| --- | --- |
| 文字・強調 | `foreground`, `muted`, `accent`, `border` |
| 背景 | `background`, `panel_background`, `popup_background`, `active_background`, `selection_background` |
| 選択中のタブ | `active_tab_foreground`, `active_tab_background` |
| CI・差分 | `success`, `failure`, `pending`, `dependency_line`, `diff_added`, `diff_removed` |

## 開発

PR の作成・更新時と `main` への push 時に、[CI](.github/workflows/ci.yml) が Linux と macOS でフォーマットの確認、`go vet`、競合検出を有効にしたテスト、CLI のビルドを実行します。

カバレッジは、Linux でテスト中に実行された Go の文の割合です。両 OS での検証に成功すると、`main` のバッジを更新します。

```sh
go test -race -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go vet ./...
```

| ディレクトリ | 役割 |
| --- | --- |
| [`cmd/ghatop`](cmd/ghatop) | CLI の起動処理と設定ファイルの場所の解決 |
| [`review`](review) | レビューのデータ型、GitHub からの取得、デモデータ、エージェントへの共有 |
| [`reviewui`](reviewui) | TUI のイベントループ、キー操作、各画面の表示 |
| [`screen`](screen) | 文字セルの配置、文字幅の計算、ANSI 描画 |
| [`internal/term`](internal/term) | 端末入力、画面サイズ、OS ごとの端末設定 |
| [`internal/workflowgraph`](internal/workflowgraph) | ワークフロー図のジョブ配置と依存線の経路計算 |

## ライセンス

ghatop には [MIT ライセンス](LICENSE)が適用されます。

<p align="center"><a href="assets/ghatop-log-mono.png">モノクロ版のマスコット</a></p>
