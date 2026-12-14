package reviewui

import (
	"os/exec"
	"slices"
	"time"

	"github.com/anton-fuji/ghatop/internal/notification"
	"github.com/anton-fuji/ghatop/review"
)

// Options configures the saved view and optional data sources for an embedded review UI.
type Options struct {
	View            review.View
	RememberView    bool // Restore the GitHub repository's filter and pane width.
	Path            string
	AI              string
	Theme           string
	ThemeFile       string
	ConfigPath      string
	Mouse           *bool // nil follows config.yaml (default enabled)
	Agent           string
	WatchCI         time.Duration
	RefreshInterval time.Duration // Poll for display updates. WatchCI takes precedence.
	Sources         map[string]review.Source
}

type app struct {
	retry         detailRetry
	quota         quotaState
	historyReload pageKey
	editor        *exec.Cmd
	zoom          zoomState
	linkResult    <-chan message
	mouse         mouseState
	replay        replayState
	Options
	prs                    []review.PR
	selected               int
	prReplaced             bool
	listTop, detailTop     int
	detailFocus            bool
	width, height          int
	prompt                 promptMode
	commandIndex           int
	prefix                 rune
	input                  []rune
	cursor                 int
	editing, loading       bool
	lastRefresh            time.Time
	refreshFailed          bool
	refreshIssue           refreshIssue
	poll                   pollSchedule
	changedChecks          map[checkID]time.Time
	motion                 motionState
	headerEnd              int
	status                 message
	ciStatus               message
	notifications          notification.Engine
	recovered              []string
	tab                    pageTab
	checkView, boothReturn checkPane
	checksTop, boothTop    int
	workflowIndex          int
	workflowChosen         bool
	historyTop             int
	radar                  bool
	runReplaced            bool
	graphTop               int
	checkChoice            string
	revealCheck            bool
	jobLog                 *jobLogView
	fileIndex, fileTop     int
	talkTop                int
	titleOpen              bool
	titleTop               int
	helpOpen               bool
	helpTop                int
	query                  string
	pages                  map[pageKey]pageData
}

func (a *app) toggleLocale() {
	if a.View.Locale == "ja" {
		a.View.Locale = "en"
	} else {
		a.View.Locale = "ja"
	}
}

func (a *app) applyEdit(result editResult) {
	a.editing = false
	if result.err != nil {
		a.status = message{"変更エラー · " + result.err.Error(), "Edit failed · " + result.err.Error()}
		return
	}
	changed := false
	if result.base.Filter != result.next.Filter {
		a.View.Filter = result.next.Filter
		a.reconcile()
		changed = true
	}
	if !slices.Equal(result.base.Details, result.next.Details) {
		a.View.Details = result.next.Details
		changed = true
	}
	a.status = message{"一致する変更がありません", "No matching view change"}
	if changed {
		a.status = message{"画面を更新しました", "View updated"}
	}
}
