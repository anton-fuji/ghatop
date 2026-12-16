package reviewui

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

var updateGolden = flag.Bool("update-golden", false, "replace the dashboard snapshots in testdata")

func demoDashboard(tb testing.TB, locale string, width, height int) *app {
	tb.Helper()
	if !review.DemoEnabled {
		tb.Skip("requires -tags demo")
	}
	view := review.DefaultView()
	view.Source = "demo"
	view.Locale = locale
	source, err := review.ResolveSource("demo", nil)
	if err != nil {
		tb.Fatal(err)
	}
	prs, err := source(tb.Context(), view)
	if err != nil {
		tb.Fatal(err)
	}
	// Rendered timestamps vary with the local time zone.
	for i := range prs {
		prs[i].UpdatedAt = time.Time{}
	}
	return &app{Options: Options{View: view}, prs: prs, selected: prs[0].Number, width: width, height: height}
}

func TestDashboardGolden(t *testing.T) {
	for _, locale := range []string{"ja", "en"} {
		for _, size := range [][2]int{{120, 28}, {32, 12}} {
			name := fmt.Sprintf("dashboard-%s-%dx%d", locale, size[0], size[1])
			t.Run(name, func(t *testing.T) {
				a := demoDashboard(t, locale, size[0], size[1])
				raw := strings.TrimPrefix(dashboardText(t, a), "\x1b[2J")
				rows := strings.Split(raw, "\x1b[")
				if len(rows) != a.height+1 || rows[0] != "" {
					t.Fatalf("unexpected frame: %q", raw)
				}
				var frame strings.Builder
				for i, row := range rows[1:] {
					line, ok := strings.CutPrefix(row, fmt.Sprintf("%d;1H", i+1))
					if !ok {
						t.Fatalf("missing cursor position for row %d: %q", i+1, row)
					}
					if got := screen.TextWidth(line); got != a.width {
						t.Fatalf("row %d width %d, want %d: %q", i+1, got, a.width, line)
					}
					frame.WriteString(strings.TrimRight(line, " "))
					frame.WriteByte('\n')
				}
				path := filepath.Join("testdata", name+".golden")
				if *updateGolden {
					if err := os.WriteFile(path, []byte(frame.String()), 0o644); err != nil {
						t.Fatal(err)
					}
					return
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(want) != frame.String() {
					t.Errorf("dashboard differs from %s\nwant:\n%s\ngot:\n%s", path, want, frame.String())
				}
			})
		}
	}
}

// Include both layout and ANSI encoding. Alternating selections ensures that
// the incremental case measures real redraws rather than repeated empty writes.
func BenchmarkDashboard(b *testing.B) {
	for _, size := range [][2]int{{120, 28}, {32, 12}} {
		for _, mode := range []string{"full", "selection"} {
			b.Run(fmt.Sprintf("%dx%d/%s", size[0], size[1], mode), func(b *testing.B) {
				a := demoDashboard(b, "ja", size[0], size[1])
				renderer := screen.NewRenderer(io.Discard)
				b.ReportAllocs()
				for b.Loop() {
					if mode == "full" {
						renderer = screen.NewRenderer(io.Discard)
					} else if a.selected == a.prs[0].Number {
						a.selected = a.prs[1].Number
					} else {
						a.selected = a.prs[0].Number
					}
					if err := renderer.Draw(a.frame()); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
