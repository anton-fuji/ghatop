# Theme gallery

[日本語](themes.ja.md) · [Configuration](configuration.md) · [Setup](#setup) · [Compare themes online](https://anton-fuji.github.io/ghatop/themes.html?lang=en)

**Dark**　[Tokyo Night](#tokyo-night) · [Iceberg](#iceberg) · [Mocha](#mocha) · [Evergreen](#evergreen) · [Ember](#ember) · [Midnight](#midnight)

**Light**　[Paper](#paper) · [Glacier](#glacier)

![Backgrounds, additions, and deletions across all eight themes](../assets/themes/overview.png)

[Open the demo](https://anton-fuji.github.io/ghatop/themes.html?lang=en) to compare diffs, PR lists, and dependency graphs side by side. Download the **YAML** for your preferred theme and follow the [setup instructions](#setup).

To use the demo offline, clone the repository and open `docs/themes.html` in your browser.

In True Color, these themes target [4.5:1 contrast](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html) for body text, selected CI statuses, and diff text. Terminals with 256 colors approximate the palette, so contrast can vary.

## Tokyo Night

[tokyo-night.yaml](../examples/themes/tokyo-night.yaml) · Blue headings on navy. Markers and backgrounds distinguish changes while the code keeps its usual text color.

![Tokyo Night PR diff](../assets/themes/tokyo-night.png)

## Iceberg

[iceberg.yaml](../examples/themes/iceberg.yaml) · Inspired by [Iceberg](https://cocopon.github.io/iceberg.vim/). A deep navy background with sage additions and salmon deletions.

![Iceberg PR diff](../assets/themes/iceberg.png)

## Mocha

[mocha.yaml](../examples/themes/mocha.yaml) · Lavender headings with mint additions and pink deletions.

![Mocha PR diff](../assets/themes/mocha.png)

## Evergreen

[evergreen.yaml](../examples/themes/evergreen.yaml) · Teal accents on deep green with orange deletions.

![Evergreen PR diff](../assets/themes/evergreen.png)

## Ember

[ember.yaml](../examples/themes/ember.yaml) · Amber headings on a warm brown background.

![Ember PR diff](../assets/themes/ember.png)

## Midnight

[midnight.yaml](../examples/themes/midnight.yaml) · Cyan additions and pink deletions on a near-black background.

![Midnight PR diff](../assets/themes/midnight.png)

## Paper

[paper.yaml](../examples/themes/paper.yaml) · Dark ink on a warm, off-white background.

![Paper PR diff](../assets/themes/paper.png)

## Glacier

[glacier.yaml](../examples/themes/glacier.yaml) · A pale blue background with teal additions and raspberry deletions.

![Glacier PR diff](../assets/themes/glacier.png)

## Setup

1. Open a theme’s YAML link and select **Download raw file** on GitHub.
2. Save the file in `themes/` next to `config.yaml`. The default directory is `~/.config/ghatop/themes/`.
3. Set `theme.file` in `config.yaml` to the path of your theme. For Mocha, use the following setting.

```yaml
theme:
  file: themes/mocha.yaml
```

Save the file to reload the theme. If the colors differ from the preview, check `theme.base`, `theme.palette` and `theme.colors` in `config.yaml`. These settings override values in the file.

### Try the demo

Run this command from the repository root and press `3` to open the diff.

```sh
go run -tags demo ./cmd/ghatop demo --theme-file examples/themes/mocha.yaml --lang en
```
