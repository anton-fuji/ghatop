package reviewui

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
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

type fileConfig struct {
	Keybindings keyReference
	Display     displaySettings `yaml:",inline"`
	Theme       struct {
		File   string
		Base   string
		Colors map[string]string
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
	if overridePath != "" {
		files.theme = snapshotThemeFile(overridePath)
		theme, err := loadThemeFile(overridePath)
		return uiConfig{keys: keys, themeFile: theme, mouse: config.Display.Mouse}, err
	}
	inline, err := parseTheme(config.Theme.Base, config.Theme.Colors)
	if err != nil {
		return uiConfig{}, fmt.Errorf("config file %q, theme: %w", configPath, err)
	}
	path := config.Theme.File
	if path == "" {
		return uiConfig{keys: keys, themeFile: inline, mouse: config.Display.Mouse}, nil
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(configPath), path)
	}
	files.theme = snapshotThemeFile(path)
	theme, err := loadThemeFile(path)
	if err != nil {
		return uiConfig{}, fmt.Errorf("config file %q, theme.file: %w", configPath, err)
	}
	if inline.Base != "" {
		theme.Base = inline.Base
	}
	maps.Copy(theme.Colors, inline.Colors)
	return uiConfig{keys: keys, themeFile: theme, mouse: config.Display.Mouse}, nil
}

func loadThemeFile(path string) (themeFile, error) {
	if path == "" {
		return themeFile{}, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return themeFile{}, fmt.Errorf("read theme: %w", err)
	}
	defer file.Close()
	config, err := decodeTheme(file)
	if err != nil {
		return themeFile{}, fmt.Errorf("theme file %q: %w", path, err)
	}
	return config, nil
}

func decodeTheme(in io.Reader) (themeFile, error) {
	var config struct {
		Base   string
		Colors map[string]string
	}
	if err := decodeSingleYAML(in, &config); err != nil {
		return themeFile{}, err
	}
	return parseTheme(config.Base, config.Colors)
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

func parseTheme(base string, overrides map[string]string) (themeFile, error) {
	if !validTheme(base) {
		return themeFile{}, fmt.Errorf("unknown base %q (choose terminal, dark, aurora or light)", base)
	}
	colors := make(map[int]themeColor, len(overrides))
	for name, value := range overrides {
		role, ok := themeRoles[name]
		if !ok {
			return themeFile{}, fmt.Errorf("unknown color role %q", name)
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
