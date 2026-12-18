# Configure ghatop

[日本語](configuration.ja.md) · [ghatop](../README.md)

## Language and appearance

[Compare seven themes and pick a YAML file](themes.md)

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

## Keybindings

Add this section to `~/.config/ghatop/config.yaml` or `$XDG_CONFIG_HOME/ghatop/config.yaml`.

```yaml
keybindings:
  file: keybindings/vim.yaml
```

Save [the example](../examples/keybindings/vim.yaml) as `keybindings/vim.yaml` relative to the directory containing `config.yaml`. Omit the `keybindings:` wrapper in that file.

```yaml
preset: vim
actions: {open: l, back: h, refresh: R}
logs: {next_error: J, previous_error: K}
prs: {graph: gx}
```

- With `preset: vim`, move with `5j`, `10k` or `20G`. Use `gt` / `gT` to switch PR tabs, `3gt` for the diff and `4gt` for checks. Omit the preset or set it to `default` to keep single-digit tabs.
- Inline settings such as `keybindings.actions.refresh` override the referenced file. Changes take effect within about a second. Invalid edits keep the previous mappings active.
- Choose a printable ASCII key or a two-key shortcut such as `gx` or `Space+x`. Reserved keys and duplicate mappings in a scope are rejected. Quitting, launching external applications, sending to agents and confirming operations keep their original keys.
- Press `g`, `Space` or `Ctrl+W` to see available continuations. Press `Esc` to cancel. In Replay, `Space` controls playback. If you bind a PR shortcut such as `Space+x`, press its second key within 400 ms in Replay. A single `Space` waits that long before toggling playback.

| Scope | Available actions |
| --- | --- |
| `actions`, `logs`, `prs` | `up`, `down`, `first`, `last`, `back`, `find`, `refresh` |
| `actions` | `open`, `manage` |
| `logs`, `prs` | `next_match`, `previous_match`, `zoom` |
| `logs` | `next_error`, `previous_error` |
| `prs` | `open`, `filter`, `title`, `next_tab`, `previous_tab`, `graph`, `history`, `radar`, `replay` |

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

### Reuse colors by name

Try `ghatop --theme tokyo-night`. In this example, editing `rose` changes both the CI failure color and the deletion marker.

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

Define literal colors in `palette` and reference them as `$name` in `colors`. Names are case-sensitive and accept ASCII letters, digits, underscores and hyphens. When using `theme.file`, inline palette entries override matching names even for references inside that file. Start with the [Tokyo Night example](../examples/themes/tokyo-night.yaml).

Set markers, text and row backgrounds independently in both PR diffs and log comparisons. For example, use `diff_added_background: default` to inherit the terminal background on added lines.

### Theme loading

Color changes appear within about a second. Invalid edits leave the last working colors in place until you fix the file. Restart ghatop after changing `mouse`, `lang` or `details`.

- A standalone theme uses top-level `base`, `palette` and `colors`. Reference it with `theme.file` in `config.yaml`. Relative paths start in the directory containing `config.yaml`, and inline settings override the referenced file.
- `--theme-file ./theme.yaml` uses the standalone file for that invocation and skips the configured theme. `--theme` overrides the base theme.
- Config values accept `default`, ANSI names such as `cyan` and `bright-red`, indices `0`–`255`, and quoted hex colors. Hex colors fall back to the nearest indexed color when truecolor is unavailable.

### Color roles

| Surface | Roles |
| --- | --- |
| Text and accents | `foreground`, `muted`, `accent`, `branch`, `border`, `key_hint` |
| Backgrounds | `background`, `panel_background`, `popup_background`, `active_background` |
| Selected row | `selection_background`, `selection_foreground`, `selection_marker`, `selection_branch` |
| Active tab | `active_tab_foreground`, `active_tab_background` |
| CI | `success`, `failure`, `pending`, `dependency_line` |
| Added marker, text and background | `diff_added`, `diff_added_text`, `diff_added_background` |
| Removed marker, text and background | `diff_removed`, `diff_removed_text`, `diff_removed_background` |
| Hunk header | `diff_hunk`, `diff_hunk_background` |
| Line numbers, separator and context | `diff_line_number`, `diff_separator`, `diff_context` |
