# Configure ghatop

[日本語](configuration.ja.md) · [ghatop](../README.md)

## Language and appearance

The default `terminal` theme inherits your terminal colors and transparency. Try `ghatop --theme aurora` on a dark background or `ghatop --theme light` on a light one. Both preserve your background. Use `ghatop --theme dark` for a fixed dark background.

In Actions and Jobs, `▌` marks the selected row, which is highlighted across its full width. Set `theme.colors.selection_background` to customize the highlight or use `default` to inherit the terminal background. Save your theme with `theme.base` as shown in the [theme reference](#theme-reference).

ghatop uses Japanese for Japanese locales and English otherwise. It checks `LC_ALL`, `LC_MESSAGES` and `LANG` in that order. Set `lang` in `config.yaml` to override the locale or use `ghatop --lang ja` for one session.

Use `details` to choose and order fields in the PR overview. The default is `[ci, branches]`.

## Automatic refresh

Set these top-level options in `~/.config/ghatop/config.yaml`. Changes take effect on the next launch.

```yaml
sync:
  mode: adaptive
  interval: 30s
```

Choose `adaptive` (default), `fixed`, or `manual`. The normal interval must be at least 5 seconds. During active CI, adaptive mode uses the shorter of the configured interval and 15 seconds. It slows down when idle or low on quota. See [refresh controls](actions.md#refresh-and-api-quotas).

## Theme reference

ghatop reads `~/.config/ghatop/config.yaml` by default. If `XDG_CONFIG_HOME` is an absolute path, it reads `ghatop/config.yaml` under that directory. Set just the color roles you want to change.

```yaml
lang: en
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

This example assumes a dark background. In the selected row, `selection_foreground` colors names and durations, `selection_marker` colors the left indicator, and `selection_branch` colors the branch name. CI symbols keep their `success` and `failure` colors. Use `key_hint` for the keys in the footer.

### Theme loading

Color changes appear within about a second. Invalid edits leave the last working colors in place until you fix the file. Restart ghatop after changing `mouse`, `lang` or `details`.

- A standalone theme uses top-level `base` and `colors`. Reference it with `theme.file` in `config.yaml`. Relative paths start in the directory containing `config.yaml`, and inline settings override the referenced file.
- `--theme-file ./theme.yaml` uses the standalone file for that invocation and skips the configured theme. `--theme` overrides the base theme.
- Config values accept `default`, ANSI names such as `cyan` and `bright-red`, indices `0`–`255`, and quoted hex colors. Hex colors fall back to the nearest indexed color when truecolor is unavailable.

### Color roles

| Surface | Roles |
| --- | --- |
| Text and accents | `foreground`, `muted`, `accent`, `branch`, `border`, `key_hint` |
| Backgrounds | `background`, `panel_background`, `popup_background`, `active_background` |
| Selected row | `selection_background`, `selection_foreground`, `selection_marker`, `selection_branch` |
| Active tab | `active_tab_foreground`, `active_tab_background` |
| CI and diffs | `success`, `failure`, `pending`, `dependency_line`, `diff_added`, `diff_removed` |
