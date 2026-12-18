package reviewui

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/screen"
)

func TestGalleryThemeContrast(t *testing.T) {
	for _, name := range []string{"tokyo-night", "mocha", "evergreen", "paper", "ember", "midnight", "glacier", "iceberg"} {
		t.Run(name, func(t *testing.T) {
			cfg, err := loadConfiguredTheme("", filepath.Join("..", "examples", "themes", name+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			renderer, err := themeRenderer(&out, cfg.Base, "xterm-256color", "truecolor", cfg.Colors)
			if err != nil {
				t.Fatal(err)
			}
			check := func(background string, roles ...string) {
				t.Helper()
				for _, role := range roles {
					c := screen.New(1, 1, nil)
					c.Text(0, 0, 1, "X", style(themeRoles[role], themeRoles[background], false))
					out.Reset()
					if err := renderer.Draw(c); err != nil {
						t.Fatal(err)
					}
					var fg, bg screen.RGB
					_, codes, _ := strings.Cut(out.String(), "\x1b[0;38;2;")
					if _, err := fmt.Sscanf(codes, "%d;%d;%d;48;2;%d;%d;%dmX", &fg.R, &fg.G, &fg.B, &bg.R, &bg.G, &bg.B); err != nil {
						t.Fatalf("%s on %s: expected truecolor, got %q", role, background, out.String())
					}
					a, b := relativeLuminance(fg), relativeLuminance(bg)
					if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < 4.5 {
						t.Errorf("%s on %s contrast %.3f:1, want at least 4.5:1", role, background, ratio)
					}
				}
			}
			check("background", "foreground", "muted", "accent", "branch", "key_hint", "success", "failure", "pending", "diff_context", "diff_line_number")
			check("panel_background", "foreground", "muted", "key_hint", "accent", "success", "failure", "pending")
			check("active_background", "foreground", "muted", "accent", "success", "failure", "pending")
			check("selection_background", "foreground", "branch", "selection_marker", "success", "failure", "pending")
			check("active_tab_background", "active_tab_foreground")
			check("diff_added_background", "diff_added_text", "diff_added", "diff_line_number")
			check("diff_removed_background", "diff_removed_text", "diff_removed", "diff_line_number")
			check("diff_hunk_background", "diff_hunk")
		})
	}
}

func relativeLuminance(c screen.RGB) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}
