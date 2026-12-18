# ghatop の設定

[English](configuration.md) · [ghatop](../README.ja.md)

## 配色と表示設定

[8 種類のテーマを見比べて YAML を選ぶ](themes.ja.md)

既定の `terminal` は端末の配色と透過設定を引き継ぎます。暗い背景なら `ghatop --theme aurora`、明るい背景なら `ghatop --theme light` で、背景を保ったまま文字や罫線の色を変えられます。背景も固定する場合は `ghatop --theme dark` を使います。

Actions とジョブの一覧では、選択行の左端に `▌` が付き、行全体に背景色が付きます。色を変えるには `theme.colors.selection_background` を指定します。`default` にすると選択行も端末の背景を引き継ぎます。テーマを保存するには、[配色リファレンス](#配色リファレンス) の `theme.base` にテーマ名を指定します。

端末の言語が日本語なら日本語、それ以外なら英語で起動します。`LC_ALL`、`LC_MESSAGES`、`LANG` の順に最初の空でない値を使います。言語を固定するには `config.yaml` の `lang` を指定します。`ghatop --lang en` のように起動時に指定すると、その回だけ設定を上書きできます。

`details` で PR 概要に表示する項目と順序を指定します。既定は `[ci, branches]` です。

## 自動更新

`~/.config/ghatop/config.yaml` のトップレベルに指定します。変更は次回起動時に反映されます。

```yaml
sync:
  mode: adaptive
  interval: 30s
```

`mode` は `adaptive`（既定）、`fixed`（固定）、`manual`（手動）から選べます。`interval` は通常時の間隔で、最短は5秒です。自動調整中の CI 実行時は設定値と15秒の短い方を使い、操作がないときや API 残量が少ないときは間隔を延ばします。[更新モードとキー操作](actions.ja.md#更新間隔と-api-の残量)

## キーバインド

`~/.config/ghatop/config.yaml` に次の設定を追加します。`XDG_CONFIG_HOME` を指定している場合は、その配下の `ghatop/config.yaml` を使います。

```yaml
keybindings:
  file: keybindings/vim.yaml
```

同じディレクトリの下に `keybindings/vim.yaml` を作り、[設定例](../examples/keybindings/vim.yaml)を保存します。単体ファイルでは `keybindings:` を付けません。

```yaml
preset: vim
actions: {open: l, back: h, refresh: R}
logs: {next_error: J, previous_error: K}
prs: {graph: gx}
```

- `preset: vim` では `5j` で5行下、`10k` で10行上、`20G` で20行目に移動できます。PR のタブは `gt` / `gT` で切り替え、`3gt` で差分、`4gt` でチェックを開きます。`preset: default` または省略時には従来どおり数字だけでタブを開けます。
- 相対パスの基準は `config.yaml` のあるディレクトリです。`config.yaml` の `keybindings.actions.refresh` などに直接書いた値は、参照先より優先します。保存後は約1秒で反映され、読み込みに失敗した場合は直前の設定を維持します。
- キーは印字可能な半角 ASCII 1文字、`gx` や `Space+x` のような2キーの組み合わせから選べます。予約済みのキーや同一画面での重複はエラーになります。終了、外部アプリの起動、AI への送信、操作確定のキーは固定です。
- `g`、`Space`、`Ctrl+W` を押すと、続けて押せるキーが表示されます。`Esc` で入力待ちを解除できます。Replay の `Space` は再生と停止に使います。PR に `Space+x` などを割り当てた場合は、Replay で 400 ミリ秒以内に次のキーを押してください。`Space` だけを押すと、400 ミリ秒後に再生と停止が切り替わります。

| 設定先 | 割り当てられる操作 |
| --- | --- |
| `actions`, `logs`, `prs` | `up`, `down`, `first`, `last`, `back`, `find`, `refresh` |
| `actions` | `open`, `manage` |
| `logs`, `prs` | `next_match`, `previous_match`, `zoom` |
| `logs` | `next_error`, `previous_error` |
| `prs` | `open`, `filter`, `title`, `next_tab`, `previous_tab`, `graph`, `history`, `radar`, `replay` |

## 配色リファレンス

起動時に `~/.config/ghatop/config.yaml` を読み込みます。`XDG_CONFIG_HOME` に絶対パスを指定している場合は、その配下の `ghatop/config.yaml` を使います。`theme.colors` に変えたい色を指定します。

```yaml
lang: ja
details: [ci, author, reviewers, branches, url]
theme:
  base: terminal
  colors:
    active_tab_foreground: cyan
    selection_background: "#283457"
    selection_foreground: "#e6edff"
    selection_marker: "#7dcfff"
    branch: "#bb9af7"
    selection_branch: "#dfc8ff"
    key_hint: "#80dfff"
    failure: bright-red
    dependency_line: "#708b9d"
```

暗い背景向けの設定例です。選択中の行では、名前や所要時間に `selection_foreground`、左端の印に `selection_marker`、ブランチ名に `selection_branch` を使います。成功・失敗の記号には引き続き `success`・`failure` が適用されます。`key_hint` はフッターの操作キーの色です。

### 色を名前で使い回す

`ghatop --theme tokyo-night` で配色を試せます。以下の例では `rose` を変えると、CI の失敗と削除記号が一緒に変わります。

```yaml
theme:
  base: tokyo-night
  palette:
    rose: "#ff7694"
    ocean: "#7dcfff"
  colors:
    failure: $rose
    diff_removed: $rose
    diff_removed_background: "#402536"
    diff_hunk: $ocean
    key_hint: $ocean
```

`palette` には色の値を直接書き、`colors` から `$名前` で参照します。名前には英数字、`_`、`-` を使えます。大文字と小文字は区別します。`theme.file` と併用すると、`config.yaml` の同名の色が参照先のファイル内でも優先されます。[Tokyo Night の設定例](../examples/themes/tokyo-night.yaml) をコピーして試せます。

PR の差分とログ比較の両方で、記号・本文・行背景を別々に指定できます。例えば追加行の背景だけを透過させるには `diff_added_background: default` を指定します。

### 配色ファイルの読み込み

起動中に配色を変更すると、約1秒で画面に反映されます。設定に誤りがある場合は直前の配色を保ち、修正後に読み込み直します。`mouse`、`lang`、`details` を変更した場合は ghatop を再起動してください。

- 単体の配色ファイルでは `base`、`palette`、`colors` を最上位に置きます。`theme.file` に相対パスを書く場合の基準は `config.yaml` のあるディレクトリです。両方に同じ項目があれば `config.yaml` の設定が優先されます。
- `--theme-file ./theme.yaml` を指定すると、その起動に限り指定した配色ファイルを使います。`--theme` でベーステーマを上書きできます。
- 値には `default`、`cyan` や `bright-red` などの ANSI 色名、`0`〜`255` の番号、引用符で囲んだ16進色を指定できます。端末が True Color に対応していない場合は、最も近い256色パレットの色を使います。

### 設定できる色

| 用途 | 設定項目 |
| --- | --- |
| 文字・強調 | `foreground`, `muted`, `accent`, `branch`, `border`, `key_hint` |
| 背景 | `background`, `panel_background`, `popup_background`, `active_background` |
| 選択行 | `selection_background`, `selection_foreground`, `selection_marker`, `selection_branch` |
| 選択中のタブ | `active_tab_foreground`, `active_tab_background` |
| CI | `success`, `failure`, `pending`, `dependency_line` |
| 追加記号・本文・背景 | `diff_added`, `diff_added_text`, `diff_added_background` |
| 削除記号・本文・背景 | `diff_removed`, `diff_removed_text`, `diff_removed_background` |
| 差分の見出し | `diff_hunk`, `diff_hunk_background` |
| 行番号・区切り・変更のない行 | `diff_line_number`, `diff_separator`, `diff_context` |
