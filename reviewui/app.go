package reviewui

import (
	"os/exec"
	"time"

	"github.com/anton-fuji/ghatop/internal/notification"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Options configures the view and optional data sources for an embedded review UI.
type Options struct {
	View            review.View
	StartOnPRs      bool // Skip the initial repository Actions view.
	RememberView    bool // Restore the GitHub repository's filter and pane width.
	Theme           string
	ThemeFile       string
	ConfigPath      string
	Mouse           *bool // nil follows config.yaml (default enabled)
	Agent           string
	AgentCommand    string // Executable accepting one CI failure report on stdin.
	WatchCI         time.Duration
	Adaptive        bool          // Adapt the display interval to activity and API quota.
	RefreshInterval time.Duration // Actions display interval. WatchCI sets the PR cadence.
	Sources         map[string]review.Source
}

type app struct {
	bind          userKeys
	count         int
	pointerInput  bool
	local         detailSearch
	localPrompt   bool
	history       searchHistories
	canvas        *screen.Canvas // borrowed by draw until the next frame
	activity      ciActivity
	panel         activityPanel
	retry         detailRetry
	quota         quotaState
	runs          runsState
	historyReload pageKey
	editor        *exec.Cmd
	zoom          zoomState
	linkResult    <-chan message
	mouse         mouseState
	replay        replayState
	Options
	prs                []review.PR
	selected           int
	prReplaced         bool
	listTop, detailTop int
	detailFocus        bool
	width, height      int
	prompt             promptMode
	commandIndex       int
	prefix             rune
	input              []rune
	cursor             int
	loading            bool
	lastRefresh        time.Time
	refreshFailed      bool
	refreshIssue       refreshIssue
	poll               pollSchedule
	syncState          syncState
	changedChecks      map[checkID]time.Time
	motion             motionState
	headerEnd          int
	status             message
	ciStatus           message
	notifications      notification.Engine
	recovered          []string
	tab                pageTab
	checkView          checkPane
	checksTop          int
	workflowIndex      int
	workflowChosen     bool
	historyTop         int
	radar              bool
	runReplaced        bool
	graphTop           int
	checkChoice        string
	revealCheck        bool
	jobLog             *jobLogView
	fileIndex, fileTop int
	pendingFile        string
	fileReplaced       bool
	talkTop            int
	titleOpen          bool
	titleTop           int
	helpOpen           bool
	helpSearch         helpSearchState
	helpTop            int
	query              string
	pages              map[pageKey]pageData
}

func (a *app) toggleLocale() {
	if a.View.Locale == "ja" {
		a.View.Locale = "en"
	} else {
		a.View.Locale = "ja"
	}
}
