<p align="center">
  <img src="assets/ghatop-log.png" width="200" height="200" alt="ghatop のマスコット">
</p>

<h1 align="center">ghatop</h1>

<p align="center">
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/ci.yml/badge.svg?branch=main" alt="main ブランチの CI"></a>
  <a href="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml?query=branch%3Amain"><img src="https://github.com/anton-fuji/ghatop/actions/workflows/security.yml/badge.svg?branch=main" alt="main ブランチのセキュリティ検査"></a>
  <a href="docs/development.ja.md"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fanton-fuji%2Fghatop%2Fcoverage-badge%2Fcoverage.json" alt="テストカバレッジ"></a>
  <a href="#インストール"><img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-555" alt="macOS / Linux"></a>
  <a href="https://github.com/anton-fuji/ghatop/commits/main/"><img src="https://img.shields.io/github/last-commit/anton-fuji/ghatop" alt="最終コミット"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT ライセンス"></a>
</p>

<p align="center">macOS と Linux のターミナルで GitHub Actions を管理。<br>ログの比較やジョブの再実行ができ、失敗情報を JSON で AI エージェントに渡せます。</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="#インストール">インストール</a> ·
  <a href="#actions-を操作する">Actions</a> ·
  <a href="#ai-やスクリプトから使う">AI と JSON</a> ·
  <a href="#キー操作">キー操作</a> ·
  <a href="https://anton-fuji.github.io/ghatop/themes.html?lang=ja">テーマ比較</a> ·
  <a href="#ドキュメント">ガイド</a>
</p>

<p align="center">
  <a href="assets/ghatop-demo-ja.gif"><img src="assets/ghatop-demo-ja.gif" width="100%" alt="ghatop の操作デモ。PR #128 の依存図とログで結合テストの失敗原因を調べ、直近8回の結果を比較してからワークフローを再生します。"></a>
</p>

## 主な機能

- **失敗原因を調べる**　ログのエラーをたどり、該当行をエディタで開いたり、前回成功したときのログと比較したりできます。
- **実行の流れを追う**　依存図やリプレイで並列ジョブの動きを確認し、直近最大8回の実行結果から不安定なジョブを探せます。
- **AI に調査を頼む**　失敗情報をコピーして渡せます。PR の CI が新たに失敗したときに、指定したプログラムへ自動で通知することもできます。

## インストール

[![Homebrew](https://img.shields.io/badge/Homebrew-292E36?style=flat-square&logo=homebrew&logoColor=FBB040)](#homebrew)
[![Go](https://img.shields.io/badge/Go-292E36?style=flat-square&logo=go&logoColor=5AD6EF)](#go)
[![Nix](https://img.shields.io/badge/Nix-292E36?style=flat-square&logo=nixos&logoColor=9CBFF5)](#nix)
[![GitHub Releases](https://img.shields.io/badge/GitHub%20Releases-292E36?style=flat-square&logo=github&logoColor=white)](#github-releases)

### Homebrew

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

インストールせずに使う場合は、対象の Git リポジトリで次のコマンドを実行します。

```sh
nix run github:anton-fuji/ghatop
```

### GitHub Releases

1. [最新リリース](https://github.com/anton-fuji/ghatop/releases/latest)から `checksums.txt` と、OS（macOS は `darwin`、Linux は `linux`）と CPU（`arm64` または `amd64`）に合うアーカイブをダウンロードします。
2. アーカイブの SHA-256 が `checksums.txt` の値と一致することを確認します。
3. アーカイブを展開し、`ghatop` を `PATH` の通ったディレクトリに置きます。

## 使い方

確認したい Git リポジトリ内で、次のコマンドを実行します。サブディレクトリからでも起動できます。

```sh
ghatop
```

ghatop は `origin` から GitHub のリポジトリを自動判別します。Git 管理外からは `ghatop --repo OWNER/REPO` で開けます。

> [!NOTE]
> GitHub CLI（`gh`）にまだログインしていない場合は、先に `gh auth login` を実行してください。

### Actions を操作する

起動すると Actions の一覧が開き、push や定期実行を含む直近30件を確認できます。`Tab` または `:prs` で PR 画面に切り替え、`:runs` で Actions に戻れます。PR から始めるには `ghatop prs` を実行します。

1. `/` を押し、`branch:main status:failure` と入力して `Enter` を押すと、main で失敗した実行だけが表示されます。
2. `j` / `k` で実行を選び、`Enter` でジョブ一覧を開きます。ジョブを選んでもう一度 `Enter` を押すとログが開きます。
3. 再実行するには `Esc` でジョブ一覧に戻り、`a` で操作を選びます。対象を確認し、大文字の `Y` で確定します。`Esc` で中止できます。

> [!IMPORTANT]
> 選んだジョブに依存する後続のジョブも再実行されます。再実行には Actions の書き込み権限が必要です。

キャンセルや手動実行、接続のトラブルについては [Actions ガイド](docs/actions.ja.md)を参照してください。

## キー操作

| キー | 操作 |
| --- | --- |
| `j` / `k` ・ `gg` / `G` | 下・上へ移動、先頭・末尾へ移動 |
| `:` / `Ctrl+P` | 今の画面で使えるコマンドを開く |
| `1` / `2` / `3` / `4` | PR の概要・会話・差分・チェックを開く |
| `gw` / `gr` | 依存図を開く・実行の流れを再生する |
| `gh` / `ga` | CI の履歴を比較する・Flaky Radar を開く |
| `]e` / `[e` | ログ内の次・前のエラーへ移動する |
| `gd` / `gf` | PR の失敗ログを成功時と比較する・該当行をエディタで開く |
| `?` / `Esc` / `q` | ヘルプを開く・戻る・終了する |

`?` で今の画面のヘルプを開けます。マウス操作やログ検索、リプレイの使い方は [PR レビューガイド](docs/review.ja.md)にまとめています。

## AI やスクリプトから使う

失敗したジョブのログで `:context` を実行し、内容を確認して `y` で JSON をコピーします。失敗したステップやファイル名・行番号、比較対象の実行 ID など、取得済みの情報を共有できます。ログ本文は含みません。機密情報を取り除いてから AI に渡してください。

スクリプトやエージェントからは、TUI を開かずに失敗したジョブを取得できます。

```sh
ghatop failures --json
```

[サンプルデータ](examples/agent-command/failure.json)で [Codex](examples/agents/codex.md) や [Claude Code](examples/agents/claude-code.md) のプロンプトを試せます。PR の CI が失敗したときに自動で通知するには、`--agent-command` で[通知用のプログラムを指定](docs/agents.ja.md#pr-の-ci-が失敗したらエージェントに通知する)します。

## ドキュメント

| ガイド | 内容 |
| --- | --- |
| [Actions](docs/actions.ja.md) | 実行一覧、ジョブの操作、API の利用制限、接続のトラブル |
| [PR のレビュー](docs/review.ja.md) | キーとマウスの操作、ログ、履歴、リプレイ |
| [AI 連携](docs/agents.ja.md) | JSON 出力、通知、再送、[Herdr 連携](docs/integrations/herdr.ja.md) |
| [キー設定](docs/configuration.ja.md#キーバインド) | Vim モードとキーの割り当て |
| [CLI](docs/cli.ja.md) | 実行一覧の JSON 出力、失敗ログ、jq・fzf・less との連携 |
| [設定](docs/configuration.ja.md) | 言語、配色、PR の概要に表示する項目 |
| [テーマギャラリー](docs/themes.ja.md) | 8 種類のプレビューと YAML 設定例 |
| [開発](docs/development.ja.md) | テスト、ベンチマーク、ディレクトリ構成 |

## 開発に参加する

Issue やプルリクエストは日本語でも英語でも歓迎します。

[貢献ガイド](CONTRIBUTING.md) · [変更履歴](CHANGELOG.md) · [脆弱性の報告](SECURITY.md) · [配布手順](RELEASING.md)

## ライセンス

ghatop には [MIT ライセンス](LICENSE)が適用されます。

<p align="center"><a href="assets/ghatop-log-mono.png">モノクロ版のマスコット</a></p>
