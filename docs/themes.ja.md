# テーマギャラリー

[English](themes.md) · [設定ガイド](configuration.ja.md) · [設定方法](#設定方法) · [テーマを比較する](https://anton-fuji.github.io/ghatop/themes.html?lang=ja)

**暗い背景**　[Tokyo Night](#tokyo-night) · [Iceberg](#iceberg) · [Mocha](#mocha) · [Evergreen](#evergreen) · [Ember](#ember) · [Midnight](#midnight)

**明るい背景**　[Paper](#paper) · [Glacier](#glacier)

![8テーマの背景色と追加・削除行の比較](../assets/themes/overview.ja.png)

[比較デモ](https://anton-fuji.github.io/ghatop/themes.html?lang=ja)でテーマを選ぶと、差分・PR 一覧・依存図を左右で比較できます。気に入った配色の **YAML** を保存し、[設定方法](#設定方法)に進みます。

オフラインで使う場合は、リポジトリを取得してブラウザで `docs/themes.html` を開きます。

各テーマは True Color で本文、選択行の CI 状態、差分の文字が背景に対して [4.5:1](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html) 以上になるよう調整しています。256 色端末では近い色に置き換わるため、見え方が変わります。

## Tokyo Night

[tokyo-night.yaml](../examples/themes/tokyo-night.yaml) · 青紫の背景に水色の見出し。追加・削除は背景と記号で区別します。

![Tokyo Night で表示した PR の差分](../assets/themes/tokyo-night.ja.png)

## Iceberg

[iceberg.yaml](../examples/themes/iceberg.yaml) · [Iceberg](https://cocopon.github.io/iceberg.vim/) を参考にした濃紺のテーマです。追加行は黄緑、削除行はサーモン色で示します。

![Iceberg で表示した PR の差分](../assets/themes/iceberg.ja.png)

## Mocha

[mocha.yaml](../examples/themes/mocha.yaml) · 紫の見出しに、ミントとピンクの差分を合わせました。

![Mocha で表示した PR の差分](../assets/themes/mocha.ja.png)

## Evergreen

[evergreen.yaml](../examples/themes/evergreen.yaml) · 深緑に青緑のアクセント。削除行はオレンジで示します。

![Evergreen で表示した PR の差分](../assets/themes/evergreen.ja.png)

## Ember

[ember.yaml](../examples/themes/ember.yaml) · 焦げ茶の背景に琥珀色の見出しを合わせました。

![Ember で表示した PR の差分](../assets/themes/ember.ja.png)

## Midnight

[midnight.yaml](../examples/themes/midnight.yaml) · 黒に近い背景で、追加は水色、削除はピンクです。

![Midnight で表示した PR の差分](../assets/themes/midnight.ja.png)

## Paper

[paper.yaml](../examples/themes/paper.yaml) · 生成りの背景に濃紺の文字を合わせた明るい配色です。

![Paper で表示した PR の差分](../assets/themes/paper.ja.png)

## Glacier

[glacier.yaml](../examples/themes/glacier.yaml) · 淡い青を基調に、追加は青緑、削除は赤紫で示します。

![Glacier で表示した PR の差分](../assets/themes/glacier.ja.png)

## 設定方法

1. 好きなテーマの YAML を開き、GitHub の **Download raw file** で保存します。
2. ファイルを `~/.config/ghatop/themes/` に置きます。設定の保存先を変更している場合は `config.yaml` と同じ場所に `themes/` を作ります。
3. `config.yaml` の `theme.file` に保存したファイル名を指定します。Mocha の例です。

```yaml
theme:
  file: themes/mocha.yaml
```

保存すると配色が切り替わります。プレビューと色が違うときは、ファイルより優先される `config.yaml` の `theme.base`、`theme.palette`、`theme.colors` を確認してください。

### デモで試す

リポジトリのルートで次のコマンドを実行し、`3` で差分を開きます。

```sh
go run -tags demo ./cmd/ghatop demo --theme-file examples/themes/mocha.yaml --lang ja
```
