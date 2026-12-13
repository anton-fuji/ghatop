<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop のマスコット">
</p>

<h1 align="center">ghatop</h1>

<p align="center">
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml/badge.svg?branch=main" alt="main ブランチの CI"></a>
  <a href="#開発"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fanton-fuji%2Fghatop%2Fcoverage-badge%2Fcoverage.json" alt="テストカバレッジ"></a>
  <a href="#デモの起動"><img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-555" alt="macOS / Linux"></a>
  <a href="https://github.com/anton-fuji/ghatop/commits/main/"><img src="https://img.shields.io/github/last-commit/anton-fuji/ghatop" alt="最終コミット"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT ライセンス"></a>
</p>

<p align="center">GitHub Actions の失敗ログや PR の差分をターミナルで確認できます。</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="#キー操作">キー操作</a> ·
  <a href="#ci-の流れを再生する">再生</a> ·
  <a href="#ci-の失敗を-codex-に送る">Codex 連携</a> ·
  <a href="#配色リファレンス">配色設定</a>
</p>

<p align="center">
  <a href="assets/ghatop-demo-ja.gif"><img src="assets/ghatop-demo-ja.gif" width="100%" alt="ghatop の操作デモ。PR 一覧からチェック結果と失敗ログを開き、依存図を確認して実行の流れを再生します。"></a>
</p>

## デモの起動

macOS または Linux と Go 1.27.5 以降が必要です。デモはサンプルデータを使うので、GitHub へのログインは不要です。

```sh
git clone https://github.com/anton-fuji/ghatop.git
cd ghatop
go run ./cmd/ghatop demo --lang ja
```

**デモで失敗したジョブを調べる**

1. 最初の PR で `4` → `Enter` の順に押し、失敗したジョブのログを開きます。
2. `Esc` でチェック結果に戻り、`gw` で依存図を開くか、`gr` で実行の流れを再生します。

`?` でヘルプを開き、`q` で終了します。

## GitHub に接続する

GitHub CLI（`gh`）をインストールし、Go の実行ファイルのインストール先を `PATH` に追加してください。次に、クローンした ghatop のディレクトリで以下を実行します。

```sh
go install ./cmd/ghatop
gh auth login
```

確認したいリポジトリのディレクトリに移動して起動します。

| コマンド | 取得するプルリクエスト（PR） |
| --- | --- |
| `ghatop` | 現在のリポジトリのオープンな PR すべて |
| `ghatop github` | 現在のリポジトリで自分にレビューを依頼された PR |
| `ghatop github --repo OWNER/REPO --scope all` | 指定したリポジトリのオープンな PR すべて |

`--repo` を省くと GitHub を指す `origin` を使います。PR が複数ページにわたる場合は自動で次のページも取得します。Git リポジトリの外で `ghatop` を起動するとデモが開きます。

**初めて開くリポジトリでは、チェックが失敗した PR だけを表示します。** 一覧には絞り込みで隠れた PR の件数も表示します。初期状態で `f` を一度押すと全件表示に切り替わります。次回からは前回のフィルターとペイン幅で開きます。

画面上部の「PR CI」は PR ごとの集計です。一覧の下に余白があるときは、個々のチェックの内訳も表示します。

GitHub のデータは30秒ごとに更新します。`r` で今すぐ更新できます。`ghatop github --refresh 10s` で間隔を変更でき、最短は5秒です。`--refresh 0` で自動更新を停止します。

画面上部の `↻ 12s` は前回の更新から12秒経ったことを示します。更新に失敗すると、次に成功するまで `!` が残ります。概要、チェック一覧、依存図では、状態が変わったジョブに3秒間 `✦` が付きます。

<details>
<summary>自動更新、API の利用制限、表示設定の保存先</summary>

画面上部に更新状況が表示されます。横幅に余裕があるときは、次の更新までの残り時間を `SYNC` のバーで確認できます。

| 表示 | 動作 |
| --- | --- |
| `FETCH` | PR を取得中です。前回取得した内容は引き続き閲覧できます。 |
| `RETRY` | 更新に失敗するたびに待ち時間が最長5分まで倍になります。設定が5分を超える場合はその間隔を保ちます。`r` ですぐに再試行できます。更新に成功すると元の間隔に戻ります。 |
| `LIMIT` | GitHub が API の利用を制限しています。残り時間がゼロになるまで、自動更新、手動更新、詳細の新規取得を停止します。 |

GitHub が再試行できる時刻を指定した場合は、その時刻まで待ちます。API の利用枠を使い切り、解除時刻が分からない場合は、利用枠を一度だけ照会します。それでも時刻が分からないときは、まず1分待ちます。制限が続くと待ち時間は最長15分まで倍になります。自動更新を無効にしている場合は、待ち時間が過ぎてから `r` を押してください。

自動更新のたびに全 PR の CI を確認し、変更のない PR ではラベルや担当者、差分の集計などを再利用します。新規または更新された PR があれば詳細を追加で取得することがあります。`r` を押したときと、前回の全件取得から5分以上経った後の最初の自動更新では、全 PR の詳細を取得します。

終了時にフィルターとペイン幅の変更をリポジトリごとに `$XDG_STATE_HOME/ghatop/views`（既定は `~/.local/state/ghatop/views`）に保存します。`demo` と `open` ではこの設定を読み書きしません。

</details>

### 接続できないとき

リポジトリのディレクトリで `ghatop doctor` を実行してください。別の場所から調べるには `--repo OWNER/REPO` を指定します。Git、GitHub CLI の認証、PR 一覧の読み取り権限、API の残量、端末の色、設定ファイル、マウスの設定、Herdr CLI の有無を確認できます。診断結果にはトークン、アカウント名、リポジトリ名、ローカルのパスが含まれないため、Issue に貼り付けられます。

PR を取得できない場合は画面の案内に従い、`r` で再試行してください。リポジトリが見つからない場合は、アクセス権限も確認してください。

## キー操作

| キー | 操作 |
| --- | --- |
| `h` / `l` | PR 一覧と詳細を切り替える |
| `j` / `k`、`gg` / `G` | 移動・スクロール、先頭・末尾に移動 |
| `1` / `2` / `3` / `4` | 概要・会話・差分・チェック |
| `[` / `]` | ファイルやワークフローの実行を切り替える |
| `f` / `r` | CI の絞り込みを切り替える・今すぐ更新する |
| `o` / `y` | ブラウザで開く・URL をコピーする |
| `:reset` | 検索を解除し、失敗した PR だけの表示と既定のペイン幅に戻す |
| `K` | PR タイトルの全文を表示する |
| `gw` / `Space b` | ワークフロー図・CI 実況席 |
| `/`、`n` / `N` | PR を検索し、次または前の結果に移動 |
| `:` / `Ctrl+P` | コマンドパレット |
| `Space l` | 日本語と英語を切り替える |
| `?` / `q` | キー操作のヘルプ・終了 |

### GitHub のリンクを開く・コピーする

GitHub に接続しているときは `o`（`:open`）でブラウザを開き、`y`（`:copy`）で URL をコピーできます。一覧ではプレビューの内容にかかわらず、選択中の PR が対象です。チェックと依存図では選択中の失敗ジョブ、ログでは表示中のジョブが対象です。失敗ジョブがないときや、再生画面と CI 実況席ではワークフローの実行ページが対象です。

macOS では `open` と `pbcopy` を使います。Linux ではブラウザ用に `xdg-open`、コピー用に `wl-copy`、`xclip`、`xsel` のいずれかをインストールしてください。

### 失敗したジョブを調べる

`4` でチェック結果を開くと、失敗したジョブが先頭に並びます。ワークフローの定義を取得できた場合は、`gw` でジョブの依存関係をたどれます。`Space` の後に `b` を押すと、CI 実況席で失敗やスキップの概要を読めます。

1. チェック結果か依存図で `{` / `}` を押して失敗したジョブを選び、`Enter` でログを開きます。失敗したステップが分かる場合はそこから表示します。
2. `/` でログを検索し、`n` / `N` で次または前の一致行に移動します。マトリクスジョブで複数の実行が失敗した場合は `[` / `]` でログを切り替えます。
3. `Esc` で元の画面に戻ります。

### マウス操作

SGR マウス入力に対応したターミナルでは、クリックで PR を選択したりタブを切り替えたりできます。PR をダブルクリックすると詳細が開きます。概要、チェック結果、依存図で失敗したジョブをダブルクリックすると、ログを確認できます。

ホイールでポインターの下にあるペインをスクロールできます。左右の境界をドラッグしてペインの幅を調整できます。GitHub に接続しているときはリポジトリごとに幅を記憶します。

ヘルプやコマンドパレットは枠の外をクリックすると閉じます。コマンドはクリックで選択し、`Enter` で実行します。

ターミナルで文字を選択したい場合は、`ghatop --mouse=false` で起動します。常に無効にするには、`config.yaml` の最上位に `mouse: false` を追加してください。起動時の指定を優先するので、`ghatop demo --mouse=true` でその回だけ有効にできます。

## CI の流れを再生する

`gr` または `:replay` で、各ジョブの開始時刻や終了時刻、並行して動いていた区間を確認できます。ワークフローを再実行した場合は、直近の試行を表示します。デモではサンプルの時刻を使います。再生時間は最長30秒です。再生してもワークフローは再実行されません。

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

Codex に CI が失敗した原因を調べてもらい、対応案を聞けます。ghatop がコードを変更したり push したりすることはありません。

次の例では自分にレビューを依頼された PR を取得します。すべてのオープンな PR を取得するには `--scope all` を追加してください。

Herdr で `hc ls` を実行し、`SESSION` を送信先の Codex セッション名か端末アドレスに置き換えてください。

```sh
ghatop github --repo OWNER/REPO --lang ja --agent SESSION
```

`Space` の後に `c` を押すか、`:ci-send` を実行すると、失敗したジョブの情報と取得できたリンクを送ります。

| 画面 | 送信する内容 |
| --- | --- |
| 一覧・概要・会話・差分 | 選択した PR で失敗したジョブ |
| チェック・依存図・再生・CI 実況席 | 選択した実行で失敗したジョブ |
| ログ | 開いているジョブと、特定できた場合は失敗したステップ名 |

更新で別の PR に選択が移ると、手動送信を一時停止します。`Enter` で選択中の PR を開くか、送信したい PR の行をクリックしてから送信してください。自動送信はそのまま続きます。

### 新たな失敗を自動で送る

`--watch-ci 30s` を付けると、初回の取得に成功した後で新たに発生した失敗を送ります。停止中に発生し、再起動後も続いている失敗も対象です。更新間隔は最短15秒で、`--refresh` よりも `--watch-ci` の指定を優先します。

同時に最大4つの宛先に送信でき、同じ宛先には1件ずつ送ります。宛先が作業中の場合は再試行します。

### worktree ごとに送信先を切り替える

監視したい GitHub リポジトリを `origin` に設定した作業ディレクトリで起動します。

```sh
ghatop github --scope all --agent auto --watch-ci 30s
```

ghatop は PR のブランチに対応する Git worktree を探します。この worktree 内で実行中の Herdr の Codex セッションが1つだけなら、そこに通知します。サブディレクトリも検索対象です。フォークからの PR やブランチをチェックアウトしていない worktree、候補が複数ある場合は対象外です。

送信直前にも宛先を確認し、作業中なら再試行します。再試行を待つ間に宛先が変わっても、新しいセッションには自動転送しません。

`--watch-ci` を省くと、宛先を確認してから手動で送れます。PR 一覧と概要にはセッションのアドレスと送信状況が表示されます。

共有後も取得対象に含まれる PR では、新しいコミットや CI の復旧を確認できます。成功した PR が絞り込みで隠れたら `f` で全件表示に切り替えてください。

<details>
<summary>再起動後の通知</summary>

`--agent` を指定すると、送信履歴と手動送信の待ち行列を `$XDG_STATE_HOME/ghatop/ci` に保存します。既定の保存先は `~/.local/state/ghatop/ci` です。リポジトリ、PR の取得範囲、送信先の指定が同じ場合は、同時に1つのプロセスだけがこの状態を使えます。別画面で閲覧する場合は `--agent` を外してください。

PR や失敗したジョブが取得結果から消えて30日経つと、次の取得に成功したときに履歴を整理します。送信待ちの履歴は残します。履歴を削除した後に同じ失敗が再び見つかると、新しい失敗として扱います。

再起動時に、失敗したジョブ、コミット、宛先を確認してから再試行します。送信途中で終了し、相手に届いたか分からない場合は、重複を避けるため自動では再送しません。必要なら対象を選び、`:ci-send` で再送してください。保存するのは識別子、送信状況、送信待ちのステップ名などです。ログ本文や PR の説明は保存しません。

</details>

## 配色と表示設定

既定のテーマは透過を含めてターミナルの配色と背景を引き継ぎます。固定のダークテーマを使うには `--theme dark` を指定します。色を個別に変える方法は [配色リファレンス](#配色リファレンス) を参照してください。

`Space` に続けて `a` を押すと、オフラインの編集欄で「担当者も出して」などの指示を試せます。`--ai codex` を指定した場合は、入力した依頼、選択中のペイン、現在の表示設定をログイン済みの Codex CLI に渡します。

`Ctrl+S` または `:w` で表示設定を保存し、`ghatop open .tui/review.json` で開き直せます。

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
| [`internal/notification`](internal/notification) | CI 通知の送信待ちキュー、再試行、送信履歴の保存 |
| [`internal/term`](internal/term) | 端末入力、画面サイズ、OS ごとの端末設定 |
| [`internal/workflowgraph`](internal/workflowgraph) | ワークフロー図のジョブ配置と依存線の経路計算 |

## ライセンス

ghatop には [MIT ライセンス](LICENSE)が適用されます。

<p align="center"><a href="assets/ghatop-log-mono.png">モノクロ版のマスコット</a></p>
