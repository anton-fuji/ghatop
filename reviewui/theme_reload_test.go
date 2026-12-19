package reviewui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anton-fuji/ghatop/screen"
)

func TestThemeWatch(t *testing.T) {
	for _, override := range []bool{false, true} {
		name := "config"
		if override {
			name = "cli"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			config, path := filepath.Join(dir, "config.yaml"), filepath.Join(dir, "night.yaml")
			write := func(file, text string) {
				t.Helper()
				if err := os.WriteFile(file+".new", []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(file+".new", file); err != nil {
					t.Fatal(err)
				}
			}
			remove := func(file string) {
				t.Helper()
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
			}
			file, base := "", ""
			if override {
				file, base = path, "terminal"
				write(path, "base: dark\n")
			}
			synctest.Test(t, func(t *testing.T) {
				var files themeFiles
				if _, err := files.prepare(config, file, base); err != nil {
					t.Fatal(err)
				}
				changes := files.watch(t.Context(), base, file)
				synctest.Wait()
				check := func(want string) {
					t.Helper()
					time.Sleep(time.Second)
					synctest.Wait()
					select {
					case got := <-changes:
						if want == "idle" {
							t.Fatal("unexpected repaint")
						}
						if (got.renderer == nil) != (want == "error") || (got.renderer != nil && got.Base != want) {
							t.Fatalf("expected %q, got %+v", want, got)
						}
					default:
						if want != "idle" {
							t.Fatalf("no update for %q", want)
						}
					}
				}
				check("idle")
				write(config, "theme:\n  file: night.yaml\n")
				if override {
					check("idle")
				} else {
					check("error") // The reference doesn't exist yet.
				}
				write(path, "base: dark\ncolors: {accent: blue}\n")
				if override {
					check("terminal")
				} else {
					check("dark")
				}
				write(path, "base: bad\n")
				check("error")
				check("idle")
				remove(path)
				check("error")
				write(path, "base: terminal\n")
				check("terminal")
				remove(config)
				if override {
					check("idle")
				} else {
					check("")
					remove(path)
					check("idle")
				}
			})
		})
	}
}

func TestThemeUpdateKeepsViewAndRepaints(t *testing.T) {
	var out bytes.Buffer
	canvas := screen.New(1, 1, nil)
	canvas.Text(0, 0, 1, "a", style(link, base, false))
	a := &app{selected: 3, detailFocus: true, query: "foo", detailTop: 7}
	updates := make(chan themeUpdate, 1)
	l := eventLoop{app: a, themes: updates, draw: screen.NewRenderer(&out).Draw}
	draw := func(update themeUpdate) string {
		t.Helper()
		out.Reset()
		updates <- update
		if l.next(t.Context(), nil, nil) {
			t.Fatal("theme update closed the TUI")
		}
		if err := l.draw(canvas); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	for _, base := range []string{"dark", "terminal"} {
		renderer, err := themeRenderer(&out, base, "", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		got := draw(themeUpdate{uiConfig{themeFile: themeFile{Base: base}}, renderer})
		if !strings.Contains(got, "a") || strings.Contains(got, ";48;") != (base == "dark") ||
			a.Theme != base || a.status != (message{}) {
			t.Fatalf("theme %q, status %+v, got %q", a.Theme, a.status, got)
		}
		if got := draw(themeUpdate{}); got != "" || a.Theme != base || a.status != themeLoadError {
			t.Fatalf("invalid settings replaced renderer: %q, %q, %+v", got, a.Theme, a.status)
		}
	}
	if a.selected != 3 || !a.detailFocus || a.query != "foo" || a.detailTop != 7 {
		t.Fatal("theme changed navigation state")
	}
}

func TestThemeOverrideRecoversAfterInvalidConfig(t *testing.T) {
	dir := t.TempDir()
	config, theme := filepath.Join(dir, "config.yaml"), filepath.Join(dir, "style.yaml")
	writeKeys(t, config, "keybindings: {preset: vim}\n")
	writeKeys(t, theme, "base: dark\n")
	synctest.Test(t, func(t *testing.T) {
		var files themeFiles
		initial, err := files.prepare(config, theme, "")
		if err != nil || !initial.keys.vim {
			t.Fatalf("initial settings: %v", err)
		}
		l := eventLoop{app: &app{}}
		l.applyTheme(initial)
		updates := files.watch(t.Context(), "", theme)
		synctest.Wait()
		save := func(path, body string) {
			t.Helper()
			writeKeys(t, path, body)
			time.Sleep(time.Second)
			synctest.Wait()
			select {
			case update := <-updates:
				l.applyTheme(update)
			default:
				t.Fatalf("no update after writing %s", path)
			}
		}
		save(config, "keybindings: [\n")
		if !l.app.bind.vim || l.app.Theme != "dark" || l.app.status != themeLoadError {
			t.Fatal("last valid settings not retained")
		}
		save(config, "lang: en\n")
		if l.app.bind.vim || l.app.status != (message{}) {
			t.Fatal("valid config failed to restore defaults")
		}
		save(theme, "base: light\n")
		if l.app.Theme != "light" {
			t.Fatal("lost CLI theme watch")
		}
	})
}
