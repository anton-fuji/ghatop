# シェルで GitHub Actions を確認する

[English](cli.md) · [ghatop](../README.ja.md)

GitHub CLI で認証した後、対象のリポジトリで実行します。別のリポジトリを調べるには `--repo OWNER/REPO` を付けてください。どのコマンドも TUI を開かずに結果を出力します。

## 実行一覧を見る

```sh
ghatop runs --json | jq -r '.runs[] | [.run_id, .branch, .workflow, .title, .status, .conclusion] | @tsv'
```

`runs` は直近30件の実行を1回のリクエストで取得します。それより前の実行も `--run ID` で1件ずつ取得できます。ID には `run_id` を指定してください。`run_number` はワークフローごとの表示番号です。

| コマンド | 出力 |
| --- | --- |
| `ghatop runs --json` | 実行一覧。取得できた場合はタイトル、実行番号、日時も表示 |
| `ghatop status --json --run 123456` | 指定した実行とそのジョブ |
| `ghatop failures --json` | 失敗したジョブ。実行中のワークフローも対象 |
| `ghatop logs --failed --json` | 失敗したジョブのログの抜粋 |

## ログを読む

```sh
ghatop logs --failed | less
```

実行やジョブを絞り込む場合は、次の数字を上のコマンドで確認した ID に置き換えてください。

```sh
ghatop logs --failed --run 123456
ghatop logs --job 987654
```

テキスト出力には実行 ID とジョブ ID ごとに見出しが付きます。最大5ジョブ、各2,500行まで表示します。ログを省略した場合や失敗したステップだけを表示する場合は、その旨を見出しの下に示します。JSON で取得するログの抜粋は、1ジョブあたり最大80行、32 KiB です。

## fzf で失敗したジョブを選ぶ

```sh
job=$(ghatop failures --json |
  jq -r '.runs[] as $run | $run.jobs[] | [.job_id, $run.branch, $run.workflow, .name] | @tsv' |
  fzf --prompt='Failed job > ' | cut -f1)
if [ -n "$job" ]; then
  ghatop logs --job "$job" | less
fi
```

各 JSON コマンドはオブジェクトを1つ出力します。該当する実行がなければ `runs` は空配列になります。処理を自動化する際は、終了コードと `truncated` を確認してください。[スキーマと出力例](../schemas/) と [AI エージェント連携](agents.ja.md) も参照してください。

> [!WARNING]
> ログ本文を取得するのは `logs` だけです。機密情報や信頼できない指示が含まれる可能性があるため、共有する前に内容を確認してください。
