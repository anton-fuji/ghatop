# Herdr で Codex に CI の失敗を送る

[English](herdr.md) · [ghatop に戻る](../../README.ja.md#ai-やスクリプトから使う)

この連携を使う場合は Herdr と付属の CLI（`hc`）が必要です。`gh auth login` で GitHub にログインし、Herdr で Codex セッションを開きます。

## セッションを指定する

Codex に CI が失敗した原因を調べてもらい、対応案を聞けます。ghatop がコードを変更したり push したりすることはありません。

次の例では自分にレビューを依頼された PR を取得します。すべてのオープンな PR を取得するには `--scope all` に変更してください。

Herdr で `hc ls` を実行し、`SESSION` を送信先の Codex セッション名か端末アドレスに置き換えてください。

```sh
ghatop --scope requested --repo OWNER/REPO --lang ja --agent SESSION
```

`Space` の後に `c` を押すか、`:ci-send` を実行すると、失敗したジョブの情報と取得できたリンクを送ります。

## worktree ごとに送信先を切り替える

監視したい GitHub リポジトリを `origin` に設定した作業ディレクトリで起動します。

```sh
ghatop prs --agent auto --watch-ci 30s
```

ghatop は PR のブランチに対応する Git worktree を探します。この worktree 内で実行中の Herdr の Codex セッションが1つだけなら、そこに通知します。サブディレクトリも検索対象です。フォークからの PR やブランチをチェックアウトしていない worktree、候補が複数ある場合は対象外です。

送信直前にも宛先を確認し、作業中なら再試行します。再試行を待つ間に宛先が変わっても、新しいセッションには自動転送しません。

`--watch-ci` を省くと、宛先を確認してから手動で送れます。PR 一覧と概要にはセッションのアドレスと送信状況が表示されます。

監視間隔や再送、履歴の保存については[自動通知の設定](../agents.ja.md#新たな失敗を自動で送る)を参照してください。
