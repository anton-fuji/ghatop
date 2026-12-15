# Configure ghatop

[日本語](configuration.ja.md) · [ghatop](../README.md)

## Language and appearance

The default theme inherits your terminal colors and background, including transparency. Use `--theme dark` for the built-in dark theme, or see the [theme reference](#theme-reference) for YAML configuration.

ghatop uses Japanese for Japanese locales and English otherwise. It checks `LC_ALL`, `LC_MESSAGES` and `LANG` in that order. Set `lang` in `config.yaml` to override the locale or use `ghatop --lang ja` for one session.

Use `details` to choose and order fields in the PR overview. The default is `[ci, branches]`.

## Theme reference

ghatop reads `~/.config/ghatop/config.yaml` by default. If `XDG_CONFIG_HOME` is an absolute path, it reads `ghatop/config.yaml` under that directory. Set just the color roles you want to change.

```yaml
lang: en
details: [ci, author, reviewers, branches, url]
theme:
  base: terminal
  colors:
    active_tab_foreground: cyan
    selection_background: 236
    failure: bright-red
    dependency_line: "#708b9d"
```

### Theme loading

Color changes appear within about a second. Invalid edits leave the last working colors in place until you fix the file. Restart ghatop after changing `mouse`, `lang` or `details`.

- A standalone theme uses top-level `base` and `colors`. Reference it with `theme.file` in `config.yaml`. Relative paths start in the directory containing `config.yaml`, and inline settings override the referenced file.
- `--theme-file ./theme.yaml` uses the standalone file for that invocation and skips the configured theme. `--theme` overrides the base theme.
- Config values accept `default`, ANSI names such as `cyan` and `bright-red`, indices `0`–`255`, and quoted hex colors. Hex colors fall back to the nearest indexed color when truecolor is unavailable.

### Color roles

| Surface | Roles |
| --- | --- |
| Text and accents | `foreground`, `muted`, `accent`, `border` |
| Backgrounds | `background`, `panel_background`, `popup_background`, `active_background`, `selection_background` |
| Active tab | `active_tab_foreground`, `active_tab_background` |
| CI and diffs | `success`, `failure`, `pending`, `dependency_line`, `diff_added`, `diff_removed` |
