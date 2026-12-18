# テーマギャラリー

[English](themes.md) · [設定ガイド](configuration.ja.md)

同じ PR の差分を 7 種類のテーマで比較できます。リポジトリのルートから、次のコマンドでテーマを試せます。起動したら `3` で差分、`4` のあとに `gw` で依存図を開きます。

```sh
go run -tags demo ./cmd/ghatop demo --theme-file examples/themes/mocha.yaml --lang ja
```

使いたい YAML を `config.yaml` と同じディレクトリの `themes/` に保存します。既定の保存先は `~/.config/ghatop/themes/` です。次の例では `config.yaml` から Mocha を読み込みます。

```yaml
theme:
  file: themes/mocha.yaml
```

別のテーマに切り替えるにはファイル名を変更します。既存の `theme.base`、`theme.palette`、`theme.colors` はファイル側の同じ設定より優先されます。

[Tokyo Night](#tokyo-night) · [Mocha](#mocha) · [Evergreen](#evergreen) · [Paper](#paper) · [Ember](#ember) · [Glacier](#glacier) · [Midnight](#midnight)

## Tokyo Night

青紫の背景に水色の見出し。追加・削除は背景と記号で区別します。

![Tokyo Night で表示した PR の差分](../assets/themes/tokyo-night.ja.png)

[tokyo-night.yaml](../examples/themes/tokyo-night.yaml)

## Mocha

紫の見出しに、ミントとピンクの差分を合わせました。

![Mocha で表示した PR の差分](../assets/themes/mocha.ja.png)

[mocha.yaml](../examples/themes/mocha.yaml)

## Evergreen

深緑に青緑のアクセント。削除行はオレンジで示します。

![Evergreen で表示した PR の差分](../assets/themes/evergreen.ja.png)

[evergreen.yaml](../examples/themes/evergreen.yaml)

## Paper

生成りの背景に濃紺の文字を合わせた明るい配色です。

![Paper で表示した PR の差分](../assets/themes/paper.ja.png)

[paper.yaml](../examples/themes/paper.yaml)

## Ember

焦げ茶の背景に琥珀色の見出しを合わせました。

![Ember で表示した PR の差分](../assets/themes/ember.ja.png)

[ember.yaml](../examples/themes/ember.yaml)

## Glacier

淡い青を基調に、追加は青緑、削除は赤紫で示します。

![Glacier で表示した PR の差分](../assets/themes/glacier.ja.png)

[glacier.yaml](../examples/themes/glacier.yaml)

## Midnight

黒に近い背景で、追加は水色、削除はピンクです。

![Midnight で表示した PR の差分](../assets/themes/midnight.ja.png)

[midnight.yaml](../examples/themes/midnight.yaml)
