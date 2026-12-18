package reviewui

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
	"go.yaml.in/yaml/v3"
)

type themeFile struct {
	Base   string
	Colors map[int]themeColor
}

type themeColor struct {
	ansi int
	rgb  *screen.RGB
}

var themeRoles = map[string]int{
	"foreground": ink, "background": base, "muted": muted, "accent": link, "branch": branchFG,
	"panel_background": chrome, "popup_background": popupBG, "border": rule,
	"active_background": active, "selection_background": selectionBG,
	"selection_foreground": selectionFG, "selection_marker": selectionMarker,
	"selection_branch": selectionBranch, "key_hint": keyHintFG,
	"active_tab_background": tabBG, "active_tab_foreground": tabFG,
	"success": green, "failure": red, "pending": yellow, "dependency_line": wire,
	"diff_added": additionFG, "diff_removed": deletionFG,
	"diff_added_text": diffAddedText, "diff_removed_text": diffRemovedText,
	"diff_added_background": diffAddedBG, "diff_removed_background": diffRemovedBG,
	"diff_hunk": diffHunkFG, "diff_hunk_background": diffHunkBG,
	"diff_line_number": diffLineNumber, "diff_separator": diffSeparator, "diff_context": diffContextFG,
}

var ansiColors = map[string]int{
	"default": 0, "black": 1, "red": 2, "green": 3, "yellow": 4,
	"blue": 5, "magenta": 6, "cyan": 7, "white": 8,
	"bright-black": 9, "bright-red": 10, "bright-green": 11, "bright-yellow": 12,
	"bright-blue": 13, "bright-magenta": 14, "bright-cyan": 15, "bright-white": 16,
}

type uiConfig struct {
	keys userKeys
	themeFile
	mouse *bool
}

func (c uiConfig) mouseEnabled(override *bool) bool {
	if override != nil {
		return *override
	}
	return c.mouse == nil || *c.mouse
}

type syncSettings struct {
	Mode     string
	Interval *time.Duration
}

func (s syncSettings) validate() error {
	switch s.Mode {
	case "", "adaptive", "fixed", "manual":
	default:
		return errors.New("sync.mode must be adaptive, fixed or manual")
	}
	if s.Interval != nil && *s.Interval < 5*time.Second {
		return errors.New("sync.interval must be at least 5s (use sync.mode: manual to disable polling)")
	}
	return nil
}

type displaySettings struct {
	Sync    syncSettings
	Mouse   *bool
	Lang    *string
	Details []review.Field
}

func (s displaySettings) apply(view *review.View) {
	if s.Lang != nil {
		view.Locale = *s.Lang
	}
	if s.Details != nil {
		view.Details = s.Details
	}
}

// ApplyViewConfig applies startup settings after locale detection and before
// CLI overrides. Theme validation waits until the theme flags are known.
func ApplyViewConfig(path string, view *review.View) error {
	opts := Options{ConfigPath: path, View: *view}
	if err := opts.ApplyStartupConfig(); err != nil {
		return err
	}
	*view = opts.View
	return nil
}

// ApplyStartupConfig loads display settings and the default GitHub refresh
// policy before the CLI applies explicit flags. Demo mode disables polling.
func (opts *Options) ApplyStartupConfig() error {
	config, err := readConfig(opts.ConfigPath, true)
	if err != nil {
		return err
	}
	config.Display.apply(&opts.View)
	policy := config.Display.Sync
	opts.Adaptive = policy.Mode == "" || policy.Mode == "adaptive"
	opts.RefreshInterval = 30 * time.Second
	if policy.Mode == "manual" {
		opts.RefreshInterval = 0
	} else if policy.Interval != nil {
		opts.RefreshInterval = *policy.Interval
	}
	return nil
}

type themeSpec struct {
	Base    string
	Palette map[string]string
	Colors  map[string]string
}

type fileConfig struct {
	Keybindings keyReference
	Display     displaySettings `yaml:",inline"`
	Theme       struct {
		File string
		Spec themeSpec `yaml:",inline"`
	}
}

func readConfig(path string, skipTheme bool) (fileConfig, error) {
	var config fileConfig
	if path == "" {
		return config, nil
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return config, fmt.Errorf("read config: %w", err)
	}
	defer file.Close()
	if skipTheme {
		// A standalone theme replaces the entire configured theme, including
		// any broken file references or mixed-in color overrides.
		var input struct {
			Display     displaySettings `yaml:",inline"`
			Theme       yaml.Node
			Keybindings keyReference
		}
		err = decodeSingleYAML(file, &input)
		config.Display = input.Display
		config.Keybindings = input.Keybindings
	} else {
		err = decodeSingleYAML(file, &config)
	}
	if err != nil && err != io.EOF {
		return config, fmt.Errorf("config file %q: %w", path, err)
	}
	// Validate the same settings on startup, in doctor and on theme reload,
	// independently of which repository the caller is opening.
	if err := config.Display.Sync.validate(); err != nil {
		return config, fmt.Errorf("config file %q: %w", path, err)
	}
	view := review.DefaultView()
	config.Display.apply(&view)
	if err := view.ValidateDisplay(); err != nil {
		return config, fmt.Errorf("config file %q: %w", path, err)
	}
	return config, nil
}

func loadConfiguredTheme(configPath, overridePath string) (uiConfig, error) {
	var files themeFiles
	return files.load(configPath, overridePath)
}

func (files *themeFiles) load(configPath, overridePath string) (uiConfig, error) {
	// Record each path before opening it, including missing references. This
	// also catches an editor replacing a file while it is being decoded.
	*files = themeFiles{config: snapshotThemeFile(configPath)}
	config, err := readConfig(configPath, overridePath != "")
	if err != nil {
		return uiConfig{}, err
	}
	files.configuredKeys = config.Keybindings
	keys, err := files.loadKeys(configPath, config.Keybindings)
	if err != nil {
		return uiConfig{}, fmt.Errorf("config file %q, keybindings: %w", configPath, err)
	}
	inline := config.Theme.Spec
	path := config.Theme.File
	if overridePath != "" {
		path = overridePath
	} else if path != "" && !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(configPath), path)
	}
	var theme themeFile
	if path == "" {
		theme, err = inline.resolve()
		if err != nil {
			return uiConfig{}, fmt.Errorf("config file %q, theme: %w", configPath, err)
		}
	} else {
		files.theme = snapshotThemeFile(path)
		file, openErr := os.Open(path)
		if openErr != nil {
			return uiConfig{}, fmt.Errorf("read theme: %w", openErr)
		}
		defer file.Close()
		theme, err = decodeTheme(file, inline)
		if err != nil {
			return uiConfig{}, fmt.Errorf("theme file %q: %w", path, err)
		}
	}
	return uiConfig{keys: keys, themeFile: theme, mouse: config.Display.Mouse}, nil
}

func decodeTheme(in io.Reader, inline themeSpec) (themeFile, error) {
	var spec themeSpec
	if err := decodeSingleYAML(in, &spec); err != nil {
		return themeFile{}, err
	}
	if inline.Base != "" {
		spec.Base = inline.Base
	}
	spec.Palette = mergeColors(spec.Palette, inline.Palette)
	spec.Colors = mergeColors(spec.Colors, inline.Colors)
	return spec.resolve()
}

func mergeColors(file, inline map[string]string) map[string]string {
	if file == nil {
		return inline
	}
	maps.Copy(file, inline)
	return file
}

func decodeSingleYAML(in io.Reader, out any) error {
	decoder := yaml.NewDecoder(in)
	decoder.KnownFields(true)
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("expected a single YAML document")
	}
	return nil
}

var paletteName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func (spec themeSpec) resolve() (themeFile, error) {
	base, overrides := spec.Base, spec.Colors
	if !validTheme(base) {
		return themeFile{}, fmt.Errorf("unknown base %q (choose %s)", base, themeNames)
	}
	palette := make(map[string]themeColor, len(spec.Palette))
	for name, value := range spec.Palette {
		if !paletteName.MatchString(name) {
			return themeFile{}, fmt.Errorf("invalid palette name %q", name)
		}
		color, err := parseThemeColor(value)
		if err != nil {
			return themeFile{}, fmt.Errorf("palette.%s: %w", name, err)
		}
		palette[name] = color
	}
	colors := make(map[int]themeColor, len(overrides))
	for name, value := range overrides {
		role, ok := themeRoles[name]
		if !ok {
			return themeFile{}, fmt.Errorf("unknown color role %q", name)
		}
		if ref, named := strings.CutPrefix(strings.TrimSpace(value), "$"); named {
			color, found := palette[ref]
			if !found {
				return themeFile{}, fmt.Errorf("%s: unknown palette color %q", name, ref)
			}
			colors[role] = color
			continue
		}
		color, err := parseThemeColor(value)
		if err != nil {
			return themeFile{}, fmt.Errorf("%s: %w", name, err)
		}
		colors[role] = color
	}
	return themeFile{Base: base, Colors: colors}, nil
}

func parseThemeColor(value string) (themeColor, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if index, ok := ansiColors[normalized]; ok {
		return themeColor{ansi: index}, nil
	}
	if index, err := strconv.Atoi(normalized); err == nil && index >= 0 && index <= 255 {
		return themeColor{ansi: index + 1}, nil
	}
	if len(normalized) == 7 && normalized[0] == '#' {
		if hex, err := strconv.ParseUint(normalized[1:], 16, 24); err == nil {
			rgb := screen.RGB{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex)}
			return themeColor{ansi: nearestANSI(rgb) + 1, rgb: &rgb}, nil
		}
	}
	return themeColor{}, fmt.Errorf("invalid color %q (use default, an ANSI name, an index from 0 to 255, or a quoted #RRGGBB)", value)
}

func nearestANSI(rgb screen.RGB) int {
	level := [...]uint8{0, 95, 135, 175, 215, 255}
	best, distance := 16, 3*256*256
	for index := 16; index < 256; index++ {
		var candidate screen.RGB
		if index < 232 {
			n := index - 16
			candidate = screen.RGB{R: level[n/36], G: level[(n/6)%6], B: level[n%6]}
		} else {
			gray := uint8(8 + (index-232)*10)
			candidate = screen.RGB{R: gray, G: gray, B: gray}
		}
		r, g, b := int(rgb.R)-int(candidate.R), int(rgb.G)-int(candidate.G), int(rgb.B)-int(candidate.B)
		if d := r*r + g*g + b*b; d < distance {
			best, distance = index, d
		}
	}
	return best
}
