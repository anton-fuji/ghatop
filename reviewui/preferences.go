package reviewui

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/anton-fuji/ghatop/review"
)

// Repository preferences never contain the
// search query, PR data, session destination or other view settings.
type preferences struct {
	Filter    review.Filter `json:"filter"`
	PaneWidth int           `json:"pane_width"`
}

func preferencePath(repo string) string {
	root := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(root) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return ""
		}
		root = filepath.Join(home, ".local", "state")
	}
	key := sha256.Sum256([]byte(strings.ToLower(repo)))
	return filepath.Join(root, "ghatop", "views", fmt.Sprintf("%x.json", key))
}

func readPreferences(path string, fallback preferences) preferences {
	var p preferences
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &p) != nil {
		return fallback
	}
	view := review.DefaultView()
	view.Filter = p.Filter
	if view.ValidateDisplay() != nil {
		p.Filter = fallback.Filter
	}
	if p.PaneWidth < 32 || p.PaneWidth > 65535 {
		p.PaneWidth = fallback.PaneWidth
	}
	return p
}

// restorePreferences returns the exit hook. Unavailable state storage must not
// block the TUI or interfere with the separate delivery state.
func (a *app) restorePreferences() func() {
	if !a.RememberView || a.View.Source != "github" {
		return func() {}
	}
	path := preferencePath(a.View.Repo)
	if path == "" {
		return func() {}
	}
	initial := readPreferences(path, preferences{Filter: a.View.Filter})
	a.View.Filter, a.mouse.preferred = initial.Filter, initial.PaneWidth
	return func() {
		current := preferences{Filter: a.View.Filter, PaneWidth: a.mouse.preferred}
		if current == initial {
			return
		}
		// Preserve independent changes from another session that exited first.
		latest := readPreferences(path, initial)
		if current.Filter == initial.Filter {
			current.Filter = latest.Filter
		}
		if current.PaneWidth == initial.PaneWidth {
			current.PaneWidth = latest.PaneWidth
		}
		current.save(path)
	}
}

func (p preferences) save(path string) {
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	file, err := os.CreateTemp(dir, ".view-*")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(p)
	if file.Close() == nil && err == nil {
		_ = os.Rename(file.Name(), path)
	}
}

// Reset only navigation preferences. Keep the locale,
// CI delivery state and user-defined detail fields intact.
func (a *app) resetPreferences() {
	a.View.Filter = review.DefaultView().Filter
	if a.View.Source == "github" {
		a.View.Filter = review.All
	}
	a.query = ""
	a.zoom = zoomState{}
	a.mouse.preferred = 0
	a.mouse.cancel()
	a.resetPagePositions()
	a.tab = overviewTab
	a.checkView = summaryPane
	a.listTop, a.detailTop = 0, 0
	a.detailFocus = false
	a.reconcile()
	a.status = message{"絞り込み・幅を初期化", "Filter and width reset"}
}
