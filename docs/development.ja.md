# 開発ガイド

[English](development.md) · [ghatop](../README.ja.md)

[貢献ガイド](../CONTRIBUTING.md) · [変更履歴](../CHANGELOG.md) · [脆弱性の報告](../SECURITY.md) · [配布手順](../RELEASING.md)

PR の作成・更新時と `main` への push 時に、[CI](../.github/workflows/ci.yml) が Ubuntu でフォーマットの確認、`go vet`、競合検出を有効にしたテスト、CLI のビルドを実行します。Linux 版と macOS 版の配布ファイルも Ubuntu で検証します。

カバレッジは、Ubuntu で `-tags demo` を付けてテストしたときに実行された Go の文の割合です。`main` への push 後に Ubuntu の検証が通ると、バッジを更新します。

[macOS のワークフロー](../.github/workflows/macos.yml) は、毎日 3:37（日本時間）とリリースの下書き作成前に、Mac 上で通常版とデモ版をテストします。[Actions](https://github.com/anton-fuji/ghatop/actions/workflows/macos.yml) から手動でも実行できます。結果は通常の CI とカバレッジのバッジに影響しません。

通常のビルドにはデモ用のコマンドやサンプルデータを含めません。GitHub に接続せずに画面を確認するには、リポジトリのルートで次のコマンドを実行します。

```sh
go run -tags demo ./cmd/ghatop demo --lang ja
```

## テスト

```sh
go test -race ./...
go test -race -tags demo -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go vet ./...
go vet -tags demo ./...
```

日英の一覧画面を保存済みの表示と比較します。意図的に表示を変えたときは `go test -tags demo ./reviewui -run '^TestDashboardGolden$' -update-golden` で更新し、差分を確認してください。

Linux の CI では文字の配置と端末入力のファズテストを各5秒間実行します。描画時間とメモリ割り当ての計測結果は GitHub Actions のジョブのサマリーで確認できます。手元での計測には `go test -tags demo ./reviewui ./internal/logview -run '^$' -bench . -benchmem` を使います。

## ディレクトリ構成

| ディレクトリ | 役割 |
| --- | --- |
| [`cmd/ghatop`](../cmd/ghatop) | CLI の起動処理と設定ファイルの場所の解決 |
| [`review`](../review) | レビューのデータ型、GitHub からの取得、デモデータ、エージェントへの共有 |
| [`reviewui`](../reviewui) | TUI のイベントループ、キー操作、各画面の表示 |
| [`screen`](../screen) | 文字セルの配置、文字幅の計算、ANSI 描画 |
| [`internal/actionsview`](../internal/actionsview) | Actions の実行・ジョブの選択、検索、更新 |
| [`internal/celltext`](../internal/celltext) | 画面とジョブログで共通の文字幅判定と折り返し |
| [`internal/citrends`](../internal/citrends) | CI 履歴の集計と Flaky Radar の判定 |
| [`internal/logview`](../internal/logview) | ジョブログの折り返し、検索、エラー行への移動 |
| [`internal/notification`](../internal/notification) | CI 通知の送信待ちキュー、再試行、送信履歴の保存 |
| [`internal/term`](../internal/term) | 端末入力、画面サイズ、OS ごとの端末設定 |
| [`internal/workflowgraph`](../internal/workflowgraph) | ワークフロー図のジョブ配置と依存線の経路計算 |
