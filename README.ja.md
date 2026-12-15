<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop のマスコット">
</p>

<h1 align="center">ghatop</h1>

<p align="center">
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml/badge.svg?branch=main" alt="main ブランチの CI"></a>
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml/badge.svg?branch=main" alt="main ブランチのセキュリティ検査"></a>
  <a href="#開発"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fanton-fuji%2Fghatop%2Fcoverage-badge%2Fcoverage.json" alt="テストカバレッジ"></a>
  <a href="#インストール"><img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-555" alt="macOS / Linux"></a>
  <a href="https://github.com/anton-fuji/ghatop/commits/main/"><img src="https://img.shields.io/github/last-commit/anton-fuji/ghatop" alt="最終コミット"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT ライセンス"></a>
</p>

<p align="center">macOS と Linux のターミナルで GitHub Actions を管理。<br>ログを比較し、失敗したジョブの情報を JSON で AI エージェントに渡せます。</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="#インストール">インストール</a> ·
  <a href="#actions-を操作する">Actions</a> ·
  <a href="#ai-やスクリプトから使う">AI と JSON</a> ·
  <a href="#キー操作">キー操作</a> ·
  <a href="#ci-の流れを再生する">再生</a> ·
  <a href="#配色リファレンス">配色設定</a>
</p>

<p align="center">
  <a href="assets/ghatop-demo-ja.gif"><img src="assets/ghatop-demo-ja.gif" width="100%" alt="ghatop の操作デモ。PR #128 の依存図とログで結合テストの失敗原因を調べ、直近8回の結果を比較してからワークフローを再生します。"></a>
</p>

## インストール

[![Homebrew](https://img.shields.io/badge/Homebrew-292E36?style=flat-square&logo=homebrew&logoColor=FBB040)](#homebrew)
[![Go](https://img.shields.io/badge/Go-292E36?style=flat-square&logo=go&logoColor=5AD6EF)](#go)
[![Nix](https://img.shields.io/badge/Nix-292E36?style=flat-square&logo=nixos&logoColor=9CBFF5)](#nix)
[![GitHub Releases](https://img.shields.io/badge/GitHub%20Releases-292E36?style=flat-square&logo=github&logoColor=white)](#github-releases)

macOS または Linux で、次のいずれかの方法を選んでください。

### Homebrew

初回リリースの公開後、Tap が更新されると利用できます。

```sh
brew install anton-fuji/tap/ghatop
```

### Go

Go 1.27.5 以降が必要です。

```sh
go install github.com/anton-fuji/ghatop/cmd/ghatop@latest
```

実行ファイルの保存先（`GOBIN`、未設定なら `$(go env GOPATH)/bin`）を `PATH` に追加してください。

### Nix

Flakes を有効にして開発版をインストールします。

```sh
nix profile install github:anton-fuji/ghatop
```

インストールせずにデモだけ試すこともできます。

```sh
nix run github:anton-fuji/ghatop -- demo --lang ja
```

### GitHub Releases

初回公開後は [GitHub Releases](https://github.com/anton-fuji/ghatop/releases) からビルド済みの実行ファイルを入手できます。

1. OS（macOS は `darwin`、Linux は `linux`）と CPU（`arm64` または `amd64`）に合うアーカイブと `checksums.txt` をダウンロードします。
2. アーカイブの SHA-256 が `checksums.txt` の値と一致することを確認します。
3. アーカイブを展開し、`ghatop` を `PATH` の通ったディレクトリに置きます。

## GitHub に接続する

GitHub CLI（`gh`）を用意し、`gh auth login` でログインします。Homebrew 版では `gh` もインストールされます。

確認したいリポジトリのディレクトリで `ghatop` を起動すると、PR の一覧や差分を確認できます。`:runs` と入力して `Enter` を押すと、Actions の実行一覧が開きます。`Space` → `l` で日本語と英語を切り替えられます。

| コマンド | 取得するプルリクエスト（PR） |
| --- | --- |
| `ghatop` | 現在のリポジトリのオープンな PR すべて |
| `ghatop --scope requested` | 現在のリポジトリで自分にレビューを依頼された PR |
| `ghatop --repo OWNER/REPO` | 指定したリポジトリのオープンな PR すべて |

通常は `ghatop` だけで、現在の Git リポジトリの `origin` から GitHub の接続先を判定します。Git 管理外ではデモを開くか確認します。`Enter` で終了し、`y` でデモを開きます。Git リポジトリは作成しません。

Actions の一覧には、push や定期実行を含むリポジトリ全体の直近30件の実行が表示されます。オープンな PR がない場合は、起動時にこの一覧が開きます。

初回はすべてのオープンな PR を表示します。`f` で CI の状態を絞り込めます。次回からは前回のフィルターとペイン幅で開きます。従来の `ghatop github` は `ghatop --scope requested` と同じ動作です。

画面上部の「PR CI」は PR ごとの集計です。一覧の下に余白があるときは、個々のチェックの内訳も表示します。

GitHub のデータは30秒ごとに更新します。`r` で今すぐ更新できます。`ghatop --refresh 10s` で間隔を変更でき、最短は5秒です。`--refresh 0` で自動更新を停止します。

画面上部の `↻ 12s` は前回の更新から12秒経ったことを示します。更新に失敗すると、次に成功するまで `!` が残ります。概要、チェック一覧、依存図では、状態が変わったジョブに3秒間 `✦` が付きます。

自動更新中は、GitHub からの取得に成功すると `● LIVE` が表示されます。実行中のジョブには回転するマークが付きます。

`:api` で REST と GraphQL の残量、リセット時刻、取得時刻を確認できます。横幅に余裕があるときは、画面上部に残りの割合が低い方を表示し、10% 以下になると `!` を付けます。PR の取得に成功した後、最大5分に1回照会します。残量の画面で `r` を押すとすぐに照会し、`Esc` で元の画面に戻ります。デモの残量はサンプルです。

<details>
<summary>自動更新、API の利用制限、表示設定の保存先</summary>

画面上部に更新状況が表示されます。横幅に余裕があるときは、次の更新までの残り時間を `SYNC` のバーで確認できます。

| 表示 | 動作 |
| --- | --- |
| `FETCH` | PR を取得中です。前回取得した内容は引き続き閲覧できます。 |
| `RETRY` | 更新に失敗するたびに待ち時間が最長5分まで倍になります。設定が5分を超える場合はその間隔を保ちます。`r` ですぐに再試行できます。更新に成功すると元の間隔に戻ります。 |
| `LIMIT` | GitHub が API の利用を制限しています。残り時間がゼロになるまで、自動更新、手動更新、詳細の新規取得を停止します。 |

ログや履歴などの詳細を取得中に、タイムアウトや一時的な接続エラーが発生した場合は、その画面を開いている間だけ3秒後に1回再試行します。`r` ですぐに再試行できます。認証エラーや権限不足はこの再試行の対象外です。

GitHub が再試行できる時刻を指定した場合は、その時刻まで待ちます。API の利用枠を使い切り、解除時刻が分からない場合は、利用枠を一度だけ照会します。それでも時刻が分からないときは、まず1分待ちます。制限が続くと待ち時間は最長15分まで倍になります。自動更新を無効にしている場合は、待ち時間が過ぎてから `r` を押してください。

自動更新のたびに全 PR の CI を確認し、変更のない PR ではラベルや担当者、差分の集計などを再利用します。新規または更新された PR があれば詳細を追加で取得することがあります。`r` を押したときと、前回の全件取得から5分以上経った後の最初の自動更新では、全 PR の詳細を取得します。

終了時にフィルターとペイン幅の変更をリポジトリごとに `$XDG_STATE_HOME/ghatop/views`（既定は `~/.local/state/ghatop/views`）に保存します。`demo` ではこの設定を読み書きしません。

</details>

### Actions の実行からログを開く

1. `:runs` で実行一覧を開きます。
2. `/` を押し、`branch:main status:failure` と入力して `Enter` を押すと、main で失敗した実行だけが残ります。`workflow:ci` や日本語の「失敗」も使えます。
3. `j` / `k` で実行を選び、`Enter` でジョブ一覧を開きます。ジョブを選んでもう一度 `Enter` を押すとログが開きます。

`Esc` で検索を解除するか、前の画面に戻ります。`?` でその画面の操作を確認できます。`o` で選択中の実行やジョブを GitHub で開き、`y` で URL をコピーできます。更新後に選択対象が見つからないときは、`j` / `k` またはクリックで選び直してください。

実行中は経過時間を表示します。完了した実行の `~` は開始から最終更新までの概算です。ジョブの所要時間は開始から完了までで、待ち時間を含みません。`—` は時刻が不明な場合や未開始のジョブを表します。

### Actions を操作する

1. `:runs` で実行を選び、`a` を押します。状態に応じて、失敗したジョブの再実行、全ジョブの再実行、キャンセル、手動実行を選べます。特定のジョブを再実行するには、ジョブ一覧で `a` を押します。再実行の対象には、そのジョブに依存する後続のジョブも含まれます。
2. `j` / `k` と `Enter` で操作を選びます。手動実行には、選んだワークフローが `workflow_dispatch` に対応している必要があります。ブランチかタグを入力し、必要に応じて `{"environment":"staging"}` のように文字列の入力値を指定します。機密情報は入力しないでください。
3. 対象を確認し、大文字の **`Y`** で確定します。`Esc` で中止できます。

操作には Actions の書き込み権限が必要です。再実行とキャンセルの直前に対象を再確認します。結果が不明な場合は自動で再送しません。もう一度操作する前に GitHub で状態を確認してください。

貼り付けを識別できる端末では、ブランチ名や JSON を1行ずつ貼り付けられます。改行を含む貼り付けは破棄されます。`Ctrl+U` で入力を消し、確認画面では `Y` を直接押してください。

### 接続できないとき

リポジトリのディレクトリで `ghatop doctor` を実行してください。別の場所から調べるには `--repo OWNER/REPO` を指定します。Git、GitHub CLI の認証、PR 一覧の読み取り権限、API の残量、端末の色、設定ファイル、マウスの設定、Herdr CLI の有無を確認できます。診断結果にはトークン、アカウント名、リポジトリ名、ローカルのパスが含まれないため、Issue に貼り付けられます。

PR を取得できない場合は画面の案内に従い、`r` で再試行してください。リポジトリが見つからない場合は、アクセス権限も確認してください。

## キー操作

GitHub にログインせずに操作を試すには、`ghatop demo --lang ja` を実行します。最初の PR で `4` → `Enter` を押すと、失敗したジョブのログが開きます。

| キー | 操作 |
| --- | --- |
| `h` / `l` | PR 一覧と詳細を切り替える |
| `j` / `k`、`gg` / `G` | 移動・スクロール、先頭・末尾に移動 |
| `1` / `2` / `3` / `4` | 概要・会話・差分・チェック |
| `[` / `]` | ファイルやワークフローの実行を切り替える |
| `f` / `r` | CI の絞り込みを切り替える・今すぐ更新する |
| `o` / `y` | ブラウザで開く・URL をコピーする |
| `z` / `:zoom` | 今のペインを最大化する。もう一度押すと元の配置に戻る |
| `:runs` | リポジトリ全体の直近30件の Actions 実行を確認する |
| `:api` | GitHub API の残量を確認する |
| `:reset` | 検索を解除し、フィルターとペイン幅を初期状態に戻す |
| `K` | PR タイトルの全文を表示する |
| `gw` / `Space b` | ワークフロー図・CI 実況席 |
| `gd` / `gf` | 失敗ログを成功時と比較する・エラーの該当行をエディタで開く |
| `ga` / `:radar` | 結果が変わりやすいジョブを探す |
| `gh` / `gr` | CI の実行履歴を開く・選択した実行を再生する |
| `/`、`n` / `N` | PR を検索し、次または前の結果に移動 |
| `:` / `Ctrl+P` | コマンドパレット |
| `Space l` | 日本語と英語を切り替える |
| `?` / `q` | キー操作のヘルプ・終了 |

### GitHub のリンクを開く・コピーする

GitHub に接続しているときは `o`（`:open`）でブラウザを開き、`y`（`:copy`）で URL をコピーできます。一覧ではプレビューの内容にかかわらず、選択中の PR が対象です。チェックと依存図では選択中の失敗ジョブ、ログでは表示中のジョブが対象です。失敗ジョブがないときや、再生画面と CI 実況席ではワークフローの実行ページが対象です。

macOS では `open` と `pbcopy` を使います。Linux ではブラウザ用に `xdg-open`、コピー用に `wl-copy`、`xclip`、`xsel` のいずれかをインストールしてください。

### 失敗したジョブを調べる

`4` で初めてチェック結果を開くと、失敗したジョブがある実行を優先して表示します。`[` / `]` で別の実行を選ぶと、更新後もその実行を表示します。ワークフローの定義を取得できた場合は、`gw` でジョブの依存関係をたどれます。`Space` の後に `b` を押すと、CI 実況席で失敗やスキップの概要を読めます。

1. チェック結果か依存図で `{` / `}` を押して失敗したジョブを選び、`Enter` でログを開きます。エラーの候補があればその前後を表示します。ファイル名と行番号を読み取れた場合はログの上部に表示します。
2. `]e` で次の候補へ、`[e` で前の候補へ移動します。目印は `!` です。
3. `/` でログを検索し、`n` / `N` で次または前の一致行に移動します。マトリクスジョブで複数の実行が失敗した場合は `[` / `]` の単押しでログを切り替えます。
4. `Esc` で元の画面に戻ります。

長いログは失敗箇所を優先して最大2,500行を表示します。`↑503` は前に503行、`↓70` は後ろに70行の省略があることを示します。取得上限の 8 MiB に達した場合、`↓?` や `↓70+` のように、残りの行数が不明であることを示します。失敗箇所が見つからないときは、特定できた失敗ステップのログを別途取得します。「ステップ」と表示された場合の行番号は、そのステップ内の番号です。

### 成功時のログと比較する

失敗ログで `gd`（`:failure-diff`）を押すと、同じワークフローとブランチの直近8回の完了履歴から、選択中の実行より前に同名のジョブが最後に成功したときのログを探します。マトリクスの条件も含めて名前が一致し、ジョブを一意に特定できる場合に比較します。

行頭のタイムスタンプを除いて比較し、成功時だけの行に `-`、失敗時だけの行に `+` を付けます。「途中省略」と表示された場合は、取得できた範囲の差分です。`/` で検索し、`Esc` で元のログに戻れます。

### エラーの該当行を開く

失敗ログで `gf`（`:source`）を押すと、選択中のエラー行や検索結果にあるファイル名と行番号を使って、手元のファイルを `$EDITOR`（未設定なら `vi`）で開きます。デモではファイル名と行番号だけを表示します。

TypeScript の `src/test.ts(7,15)` や Java の `Foo.java:42` などを認識します。`EDITOR='nvim -c "set number"'` のように引数を引用符で囲めます。変数展開やシェルコマンドの置換は行いません。

対象は、`origin` が表示中のリポジトリと一致し、Git が追跡しているファイルに限ります。候補が複数ある場合やシンボリックリンクは開きません。手元のコードが CI 実行時と異なる場合は、行番号がずれることがあります。

### マウス操作

SGR マウス入力に対応したターミナルでは、クリックで PR を選択したりタブを切り替えたりできます。PR をダブルクリックすると詳細が開きます。概要、チェック結果、依存図で失敗したジョブをダブルクリックすると、ログを確認できます。

ホイールでポインターの下にあるペインをスクロールできます。左右の境界をドラッグしてペインの幅を調整できます。GitHub に接続しているときはリポジトリごとに幅を記憶します。

ヘルプやコマンドパレットは枠の外をクリックすると閉じます。コマンドはクリックで選択し、`Enter` で実行します。

ターミナルで文字を選択したい場合は、`ghatop --mouse=false` で起動します。常に無効にするには、`config.yaml` の最上位に `mouse: false` を追加してください。起動時の指定を優先するので、`ghatop demo --mouse=true` でその回だけ有効にできます。

## CI の実行履歴を比較する

`gh` または `:history` で、同じリポジトリとブランチで完了したワークフローの実行を直近8件まで比較できます。左から古い順に並び、再実行した場合は最後の結果だけを使います。`[` / `]` でワークフローを切り替え、`Esc` でチェック結果に戻ります。

- 成功率は成功・失敗・タイムアウトの合計に占める成功の割合です。スキップやキャンセルなどの `−`、未実行の `·`、同じ実行内で名前が重複した `?` は集計から外します。
- `~` は成功と失敗が2回以上切り替わったジョブです。コードの変更でも結果は変わるので、不安定なテストを探すときの目安にしてください。
- グラフの横に最新の実行の所要時間と前回比を表示します。
- 履歴が4件以上あり、画面の幅に余裕があるときは、ジョブごとに前半と後半の成功率を並べて表示します。

同じ PR と実行では、履歴、Flaky Radar、ログの差分で実行一覧を共有します。取得時刻は GitHub CLI から一覧を読み込んだ時刻です。通常は最長1分前の一覧を使う場合があります。どの画面でも `r` を押すと一覧を取り直し、ほかの2画面にも反映します。完了したジョブの情報は試行ごとに24時間キャッシュします。

### Flaky Radar で結果のばらつきを調べる

`ga`（`:radar`）で、同じジョブの成功と失敗が何回入れ替わったかを確認できます。再実行で直前の試行と結果が変わったジョブや、同じコミットで成功と失敗の両方を記録したジョブを優先して表示します。

再実行前の結果は、この画面を開いたときだけ追加で取得します。成功率と反転回数には各実行の最後の試行だけを使います。環境の変化でも結果は変わるため、不安定なテストを探す手がかりとして使ってください。`gh` で履歴に切り替えられます。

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

## AI やスクリプトから使う

ghatop は単体で使えます。AI に調査を頼むときは、普段使っているエージェントに失敗情報を JSON で渡せます。JSON の作成に専用のプラグインは不要です。

1. PR を選び、`4` → `Enter` で失敗したジョブのログを開きます。
2. `:context` と入力して `Enter` を押し、JSON の内容を確認して `y` でコピーします。
3. 機密情報を取り除いてからエージェントに貼り付け、「どのステップで失敗した？ 次に何を確認すればいい？」と質問します。

JSON には、取得済みの情報に応じて、失敗したステップ、ファイル名と行番号、比較対象の成功時の実行 ID、直近の結果が含まれます。ログ本文は含みません。

[架空の CI データ](examples/agent-command/failure.json)で、[Codex](examples/agents/codex.md) や [Claude Code](examples/agents/claude-code.md) 向けのプロンプトを試せます。

`:timeline` には、起動後に観測した PR の CI 失敗、通知の結果、新しいコミット、復旧を新しい順に最大100件表示します。

### ターミナルで JSON を取得する

現在のリポジトリで失敗したジョブを取得します。別のリポジトリを指定するには `--repo OWNER/REPO` を追加してください。

```sh
ghatop failures --json
```

直近の実行状況を確認します。

```sh
ghatop status --json
```

実行 ID を指定して失敗したジョブのログを取得します。

```sh
ghatop logs --failed --json --run 123456
```

ジョブ ID を指定してログを取得します。

```sh
ghatop logs --job 987654 --json
```

対象は直近30件の実行です。`--run ID` で過去の実行も指定できます。`status` に `--run` を付けるとジョブも取得します。出力は `schema_version: 1` で、最大100ジョブ、ログは最大5件（各80行かつ32 KiB以内）です。`truncated` で省略の有無を確認できます。ログ本文を取得するのは `logs` のみです。機密情報や外部からの指示が混ざる可能性があるため、AI に渡す前に内容を確認してください。

`failures` と `logs --failed` は実行中のワークフローでも、すでに失敗したジョブを取得します。[JSON Schema と出力例](schemas/)で各フィールドを確認できます。

### PR の CI が失敗したらエージェントに通知する

`/path/to/adapter` を、標準入力から JSON を読み取る信頼できるプログラムのパスに置き換えてください。エージェントに接続する前に、[通知を手元で受け取るサンプル](examples/README.md#save-a-failure-locally)で動作を確認できます。

```sh
ghatop --agent-command /path/to/adapter --watch-ci 30s
```

手動で送る場合は `--watch-ci 30s` を省きます。Codex セッションに直接送る場合は、[Herdr 連携](docs/integrations/herdr.ja.md)を参照してください。`--agent-command` と `--agent` は併用できません。

引数は渡しません。標準入力に `repo` と `failures` を含む JSON を1行渡します。ログ本文は含みません。受理したら終了コード `0`、未受理で再試行できる場合だけ `75` を返してください。起動後のその他の異常終了やタイムアウトでは、重複を避けるため自動再送しません。

### 手動で送る範囲を選ぶ

`Space` の後に `c` を押すか、`:ci-send` を実行すると、失敗したジョブの情報と取得できたリンクを送ります。

| 画面 | 送信する内容 |
| --- | --- |
| 一覧・概要・会話・差分 | 選択した PR で失敗したジョブ |
| チェック・依存図・履歴・レーダー・再生・CI 実況席 | 選択した実行で失敗したジョブ |
| ログ | 開いているジョブと、特定できた場合は失敗したステップ名 |
| ログの差分 | 失敗したジョブの情報に、比較元の実行 ID とジョブ ID を追加。ログ本文は送信しません |

更新で別の PR に選択が移ると、手動送信を一時停止します。`Enter` で選択中の PR を開くか、送信したい PR の行をクリックしてから送信してください。自動送信はそのまま続きます。

### 新たな失敗を自動で送る

`--watch-ci 30s` を付けると、初回の取得に成功した後で新たに発生した失敗を送ります。停止中に発生し、再起動後も続いている失敗も対象です。更新間隔は最短15秒で、`--refresh` よりも `--watch-ci` の指定を優先します。

同時に最大4つの宛先に送信でき、同じ宛先には1件ずつ送ります。宛先が作業中の場合は再試行します。

共有後も取得対象に含まれる PR では、新しいコミットや CI の復旧を確認できます。成功した PR が絞り込みで隠れたら `f` で全件表示に切り替えてください。

<details>
<summary>再起動後の通知</summary>

`--agent` または `--agent-command` を指定すると、送信履歴と手動送信の待ち行列を `$XDG_STATE_HOME/ghatop/ci` に保存します。既定の保存先は `~/.local/state/ghatop/ci` です。リポジトリ、PR の取得範囲、送信先の指定が同じ場合、同時にこの状態を使えるのは1つのプロセスだけです。別画面で閲覧する場合は、送信先も `--watch-ci` も指定せずに起動してください。

PR や失敗したジョブが取得結果から消えて30日経つと、次の取得に成功したときに履歴を整理します。送信待ちの履歴は残します。履歴を削除した後に同じ失敗が再び見つかると、新しい失敗として扱います。

再起動時に、失敗したジョブ、コミット、宛先を確認してから再試行します。送信途中で終了し、相手に届いたか分からない場合は、重複を避けるため自動では再送しません。必要なら対象を選び、`:ci-send` で再送してください。保存するのは識別子、送信状況、送信待ちのステップ名などです。ログ本文や PR の説明は保存しません。

</details>

## 配色と表示設定

既定のテーマは透過を含めてターミナルの配色と背景を引き継ぎます。固定のダークテーマを使うには `--theme dark` を指定します。色を個別に変える方法は [配色リファレンス](#配色リファレンス) を参照してください。

端末の言語が日本語なら日本語、それ以外なら英語で起動します。`LC_ALL`、`LC_MESSAGES`、`LANG` の順に最初の空でない値を使います。言語を固定するには `config.yaml` の `lang` を指定します。`ghatop --lang en` のように起動時に指定すると、その回だけ設定を上書きできます。

`details` で PR 概要に表示する項目と順序を指定します。既定は `[ci, branches]` です。

## 配色リファレンス

起動時に `~/.config/ghatop/config.yaml` を読み込みます。`XDG_CONFIG_HOME` に絶対パスを指定している場合は、その配下の `ghatop/config.yaml` を使います。`theme.colors` に変えたい色を指定します。

```yaml
lang: ja
details: [ci, author, reviewers, branches, url]
theme:
  base: terminal
  colors:
    active_tab_foreground: cyan
    selection_background: 236
    failure: bright-red
    dependency_line: "#708b9d"
```

### 配色ファイルの読み込み

起動中に配色を変更すると、約1秒で画面に反映されます。設定に誤りがある場合は直前の配色を保ち、修正後に読み込み直します。`mouse`、`lang`、`details` を変更した場合は ghatop を再起動してください。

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

[貢献ガイド](CONTRIBUTING.md) · [変更履歴](CHANGELOG.md) · [脆弱性の報告](SECURITY.md) · [配布手順](RELEASING.md)

PR の作成・更新時と `main` への push 時に、[CI](.github/workflows/ci.yml) が Linux と macOS でフォーマットの確認、`go vet`、競合検出を有効にしたテスト、CLI のビルドを実行します。

カバレッジは Linux でのテスト中に実行された Go の文の割合です。両 OS での検証に成功すると、`main` のバッジを更新します。

```sh
go test -race -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go vet ./...
```

日英の一覧画面を保存済みの表示と比較します。意図的に表示を変えたときは `go test ./reviewui -run '^TestDashboardGolden$' -update-golden` で更新し、差分を確認してください。

Linux の CI では文字の配置と端末入力のファズテストを各5秒間実行します。描画時間とメモリ割り当ての計測結果は GitHub Actions のジョブのサマリーで確認できます。手元での計測には `go test ./reviewui -run '^$' -bench '^BenchmarkDashboard$' -benchmem` を使います。

| ディレクトリ | 役割 |
| --- | --- |
| [`cmd/ghatop`](cmd/ghatop) | CLI の起動処理と設定ファイルの場所の解決 |
| [`review`](review) | レビューのデータ型、GitHub からの取得、デモデータ、エージェントへの共有 |
| [`reviewui`](reviewui) | TUI のイベントループ、キー操作、各画面の表示 |
| [`screen`](screen) | 文字セルの配置、文字幅の計算、ANSI 描画 |
| [`internal/actionsview`](internal/actionsview) | Actions の実行・ジョブの選択、検索、更新 |
| [`internal/citrends`](internal/citrends) | CI 履歴の集計と Flaky Radar の判定 |
| [`internal/logview`](internal/logview) | ジョブログの折り返し、検索、エラー行への移動 |
| [`internal/notification`](internal/notification) | CI 通知の送信待ちキュー、再試行、送信履歴の保存 |
| [`internal/term`](internal/term) | 端末入力、画面サイズ、OS ごとの端末設定 |
| [`internal/workflowgraph`](internal/workflowgraph) | ワークフロー図のジョブ配置と依存線の経路計算 |

## ライセンス

ghatop には [MIT ライセンス](LICENSE)が適用されます。

<p align="center"><a href="assets/ghatop-log-mono.png">モノクロ版のマスコット</a></p>
