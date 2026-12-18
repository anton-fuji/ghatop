# Theme gallery

[日本語](themes.ja.md) · [Configuration](configuration.md)

Compare seven themes on the same PR diff. Run the demo from the repository root. Press `3` for the diff or `4` followed by `gw` for the dependency graph.

```sh
go run -tags demo ./cmd/ghatop demo --theme-file examples/themes/mocha.yaml --lang en
```

Save a YAML file in the `themes/` directory next to `config.yaml`, normally `~/.config/ghatop/themes/`. This example loads Mocha from `config.yaml`.

```yaml
theme:
  file: themes/mocha.yaml
```

Change the filename to switch themes. Existing inline values in `theme.base`, `theme.palette` and `theme.colors` override matching settings in the file.

[Tokyo Night](#tokyo-night) · [Mocha](#mocha) · [Evergreen](#evergreen) · [Paper](#paper) · [Ember](#ember) · [Glacier](#glacier) · [Midnight](#midnight)

## Tokyo Night

Blue headings on navy. Markers and backgrounds distinguish changes while the code keeps its usual text color.

![Tokyo Night PR diff](../assets/themes/tokyo-night.png)

[tokyo-night.yaml](../examples/themes/tokyo-night.yaml)

## Mocha

Lavender headings with mint additions and pink deletions.

![Mocha PR diff](../assets/themes/mocha.png)

[mocha.yaml](../examples/themes/mocha.yaml)

## Evergreen

Teal accents on deep green with orange deletions.

![Evergreen PR diff](../assets/themes/evergreen.png)

[evergreen.yaml](../examples/themes/evergreen.yaml)

## Paper

Dark ink on a warm, off-white background.

![Paper PR diff](../assets/themes/paper.png)

[paper.yaml](../examples/themes/paper.yaml)

## Ember

Amber headings on a warm brown background.

![Ember PR diff](../assets/themes/ember.png)

[ember.yaml](../examples/themes/ember.yaml)

## Glacier

A pale blue background with teal additions and raspberry deletions.

![Glacier PR diff](../assets/themes/glacier.png)

[glacier.yaml](../examples/themes/glacier.yaml)

## Midnight

Cyan additions and pink deletions on a near-black background.

![Midnight PR diff](../assets/themes/midnight.png)

[midnight.yaml](../examples/themes/midnight.yaml)
