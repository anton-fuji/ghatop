package reviewui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestPatchTracksBothLineNumbersAndWraps(t *testing.T) {
	const patch = "@@ -98,3 +203,3 @@\n context\n-old\n+replacement longer than one terminal row\n context"
	lines, digits := parsePatch(patch)
	if digits != 3 || len(lines) != 5 ||
		lines[1].old != 98 || lines[1].new != 203 ||
		lines[2].old != 99 || lines[2].new != 0 ||
		lines[3].old != 0 || lines[3].new != 204 ||
		lines[4].old != 100 || lines[4].new != 205 {
		t.Fatalf("unexpected patch positions: %+v (%d digits)", lines, digits)
	}
	rows, _ := patchRows(patch, 25)
	for i, row := range rows {
		if row.mark == "+" {
			if i+1 == len(rows) || rows[i+1].mark != "↳" || rows[i+1].numbers != "" {
				t.Fatalf("wrapped addition repeated the line number or marker: %+v", rows)
			}
			return
		}
	}
	t.Fatalf("addition missing: %+v", rows)
}

func TestHunkHeaderWrapsWithVisibleContinuation(t *testing.T) {
	rows, _ := patchRows("@@ -18,3 +18,4 @@ func veryLongWidgetName() {\n+new", 24)
	if len(rows) < 3 || !strings.HasPrefix(rows[0].text, "@@ ") || !strings.HasPrefix(rows[1].text, "↳ ") {
		t.Fatalf("unexpected hunk wrap: %+v", rows)
	}
}

func TestTerminalDiffUsesDefaultForegroundForCode(t *testing.T) {
	var out strings.Builder
	renderer, err := themeRenderer(&out, "terminal", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	canvas := screen.New(32, 4, nil)
	a := app{}
	a.drawPatch(canvas, 0, 0, 32, 4, "@@ -1 +1 @@\n-old\n+new")
	if err := renderer.Draw(canvas); err != nil {
		t.Fatal(err)
	}
	draw := out.String()
	for _, want := range []string{"\x1b[0;1;32m+", "\x1b[0;1;31m−", "\x1b[0mnew", "\x1b[0mold"} {
		if !strings.Contains(draw, want) {
			t.Errorf("expected %q in %q", want, draw)
		}
	}
}

func TestCustomDiffColorsInPatchAndJobComparison(t *testing.T) {
	cfg, err := decodeTheme(strings.NewReader(`
base: terminal
colors:
  diff_added: 99
  diff_removed: 98
  diff_added_text: 101
  diff_removed_text: 102
  diff_added_background: 103
  diff_removed_background: 104
  diff_hunk: 105
  diff_hunk_background: 106
  diff_line_number: 107
  diff_separator: 108
  diff_context: 109
`), themeSpec{})
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{
		"38;5;99;48;5;103m\\+", "38;5;98;48;5;104m",
		`38;5;101;48;5;103m[^\x1b]*new`, `38;5;102;48;5;104m[^\x1b]*old`,
		"38;5;105;48;5;106m", "38;5;107;", "38;5;108;", "38;5;109m",
	}
	checkDiffColors(t, cfg, expected)
	cfg.Base = "dark"
	checkDiffColors(t, cfg, []string{`38;5;101;48;5;103m[^\x1b]*new`, `38;5;102;48;5;104m[^\x1b]*old`})
}

func TestDarkDiffTextInheritsMarkerColors(t *testing.T) {
	cfg, err := decodeTheme(strings.NewReader(`
base: dark
colors:
  diff_added: 99
  diff_removed: 98
  diff_added_background: 77
  diff_removed_background: 203
`), themeSpec{})
	if err != nil {
		t.Fatal(err)
	}
	checkDiffColors(t, cfg, []string{`38;5;99;48;5;77m[^\x1b]*new`, `38;5;98;48;5;203m[^\x1b]*old`})
}

func checkDiffColors(t *testing.T, cfg themeFile, expected []string) {
	t.Helper()
	for _, comparison := range []bool{false, true} {
		var out strings.Builder
		renderer, err := themeRenderer(&out, cfg.Base, "xterm-256color", "", cfg.Colors)
		if err != nil {
			t.Fatal(err)
		}
		canvas := screen.New(68, 7, nil)
		a := app{Theme: cfg.Base}
		if comparison {
			log := review.JobLog{Lines: []string{"@@ -1 +1 @@", "- old", "+ new", "  context"}}
			a.jobLog = &jobLogView{original: &jobLogView{}}
			rows := a.jobLog.Layout(log, 59, 7, true)
			a.drawLogRows(canvas, log, rows, 0, 7, 1, false)
		} else {
			a.drawPatch(canvas, 0, 0, 68, 7, "@@ -1 +1 @@\n-old\n+new\n context")
		}
		if err := renderer.Draw(canvas); err != nil {
			t.Fatal(err)
		}
		for _, want := range expected {
			if !regexp.MustCompile(want).MatchString(out.String()) {
				t.Errorf("theme=%s comparison=%v: missing %q", cfg.Base, comparison, want)
			}
		}
	}
}
