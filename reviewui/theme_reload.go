package reviewui

import (
	"context"
	"os"
	"reflect"
	"time"

	"github.com/anton-fuji/ghatop/screen"
)

type themeFiles struct {
	config, theme, keys themeSnapshot
	configuredKeys      keyReference
}

type themeSnapshot struct {
	path string
	info os.FileInfo
}

func snapshotThemeFile(path string) themeSnapshot {
	if path == "" {
		return themeSnapshot{}
	}
	info, _ := os.Stat(path)
	return themeSnapshot{path, info}
}

func (s themeSnapshot) changed() bool {
	next := snapshotThemeFile(s.path).info
	if s.info == nil || next == nil {
		return s.info != next
	}
	return !os.SameFile(s.info, next) || s.info.Size() != next.Size() ||
		s.info.Mode() != next.Mode() || !s.info.ModTime().Equal(next.ModTime())
}

type themeUpdate struct {
	uiConfig
	renderer *screen.Renderer
}

func (f *themeFiles) prepare(configPath, override, fixedBase string) (themeUpdate, error) {
	colors, err := f.load(configPath, override)
	if err != nil {
		return themeUpdate{}, err
	}
	if fixedBase != "" {
		colors.Base = fixedBase
	}
	renderer, err := themeRenderer(os.Stdout, colors.Base, os.Getenv("TERM"), os.Getenv("COLORTERM"), colors.Colors)
	return themeUpdate{colors, renderer}, err
}

// watch owns a copy of the file snapshots. Idle ticks do no YAML parsing,
// send no events and never wake the UI to repaint an unchanged frame.
func (f themeFiles) watch(ctx context.Context, fixedBase, override string) <-chan themeUpdate {
	if f.config.path == "" && f.theme.path == "" {
		return nil
	}
	changes := make(chan themeUpdate)
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		failed := false
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			if !f.config.changed() && !f.theme.changed() && !f.keys.changed() {
				continue
			}
			// With a CLI theme, unrelated changes to the config need no repaint.
			// A failed load may have stopped before recording the theme or keys.
			// Always rebuild the watch set on the next edit in that case.
			if !failed && override != "" && !f.theme.changed() && !f.keys.changed() {
				snapshot := snapshotThemeFile(f.config.path)
				if config, err := readConfig(f.config.path, true); err == nil && reflect.DeepEqual(f.configuredKeys, config.Keybindings) {
					f.config = snapshot
					continue
				}
			}
			update, err := f.prepare(f.config.path, override, fixedBase)
			failed = err != nil
			if failed {
				update = themeUpdate{}
			}
			select {
			case <-ctx.Done():
				return
			case changes <- update:
			}
		}
	}()
	return changes
}

var themeLoadError = message{"設定エラー · 前の設定を維持", "Config error · kept settings"}

func (l *eventLoop) applyTheme(update themeUpdate) {
	if update.renderer == nil {
		if l.app.status == (message{}) {
			l.app.status = themeLoadError
		}
		return
	}
	if l.app.status == themeLoadError {
		l.app.status = message{}
	}
	// A fresh renderer invalidates the row cache even when only RGB values
	// changed. Diff highlighting also depends on the effective base theme.
	l.draw = update.renderer.Draw
	l.app.Theme = update.Base
	l.app.bind = update.keys
	l.app.count, l.app.prefix = 0, 0
	l.app.replay.spaceTimeout = nil
}
