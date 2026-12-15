package reviewui

import (
	"fmt"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/internal/logview"
	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

const logBodyTop = 5

type jobLogView struct {
	parentZoom zoomState
	repository bool // A repository Actions run is independent of the selected PR.
	original   *jobLogView
	pr         review.PR
	workflow   review.Workflow
	targets    []review.CIFailure
	index      int
	logview.Viewport
	bracket      rune
	bracketCount int
	timeout      <-chan time.Time
}

func newJobLogView(targets []review.CIFailure, index int) *jobLogView {
	v := &jobLogView{targets: targets, index: index}
	v.Reset()
	return v
}

// Each log owns its zoom until it closes, including a nested comparison.
func (a *app) enterLog(targets []review.CIFailure, index int) {
	a.jobLog = newJobLogView(targets, index)
	a.jobLog.parentZoom, a.zoom = a.zoom, zoomState{}
}

func (a *app) openRunLog(check review.Check) {
	a.enterLog([]review.CIFailure{{Check: check}}, 0)
	a.jobLog.repository = true
	a.runs.open = false
	a.status = message{}
}

var prLogOnly = message{"PRの失敗ログで利用できます", "Requires a failed PR job"}

func (v *jobLogView) mark() (string, int) {
	c := v.target().Check
	if strings.EqualFold(c.Outcome, "cancelled") {
		return "−", muted
	}
	return jobMark(review.Job{State: c.State, Outcome: c.Outcome})
}

func (v *jobLogView) target() review.CIFailure { return v.targets[v.index] }

func (v *jobLogView) key() pageKey {
	target := v.target()
	key := pageKey{tab: jobLogTab, pr: target.PRNumber, run: target.Check.RunID, job: target.Key()}
	if v.original != nil {
		key.tab = failureDiffTab
	}
	return key
}

func (a *app) canSendRunLog() bool {
	if a.jobLog == nil || !a.jobLog.repository || a.Agent == "auto" || a.failureSelectionIssue() != (message{}) {
		return false
	}
	data, ok := a.pages[a.jobLog.key()]
	return ok && data.err == nil
}

func (a *app) handleJobLogKey(key rune) {
	view := a.jobLog
	if key == 'h' {
		key = 27
	}
	if key == previousError || key == nextError {
		a.jumpError(key == previousError, 1)
		return
	}
	if view.original != nil {
		switch key {
		case 27:
			a.toggleFailureDiff()
			return
		case '[', ']':
			return
		}
	}
	if a.zoom.top == &view.Top && (key == 'r' || key == '[' || key == ']') {
		a.zoom.top = nil
	}
	switch key {
	case clearSearch:
		a.searchJobLog("")
	case 27:
		delete(a.pages, view.key())
		a.jobLog, a.zoom = nil, view.parentZoom
		if view.repository {
			a.runs.open = true
		}
		if !a.detailFocus {
			a.reconcileAfterRefresh()
		}
		a.status = message{}
	case 'r':
		if view.original != nil {
			a.reloadHistory()
		}
		delete(a.pages, view.key())
		view.Reset()
		a.status = message{}
	case '[', ']':
		if len(view.targets) < 2 {
			return
		}
		delete(a.pages, view.key())
		step := 1
		if key == '[' {
			step = -1
		}
		view.index = (view.index + step + len(view.targets)) % len(view.targets)
		a.checkChoice = view.target().Key()
		view.Reset()
		a.status = message{}
	case '/':
		a.openPrompt(logSearchPrompt, view.Query)
	case 'n', 'N':
		if view.Query != "" {
			a.nextLogMatch(key == 'N', false)
		}
	case term.Up, term.Down, term.PageUp, term.PageDown, term.Home, term.End, 'j', 'k', 4, 21, 6, 2:
		view.MoveTo(view.Top + scrollOffset(key, max(1, a.height-2-a.logStart())))
	}
}

func (a *app) searchJobLog(query string) {
	a.jobLog.SetQuery(query)
	a.status = message{}
	if query != "" {
		a.nextLogMatch(false, true)
	}
}

func (a *app) nextLogMatch(backward, includeCurrent bool) {
	view := a.jobLog
	log := a.pages[view.key()].log
	if len(log.Lines) == 0 || view.RowCount() == 0 {
		return
	}
	if view.Find(backward, includeCurrent) {
		number := log.OmittedBefore + view.Match + 1
		a.status = message{fmt.Sprintf("検索結果 · %d行", number), fmt.Sprintf("Match · line %d", number)}
		return
	}
	a.status = message{"ログに一致する行がありません", "No matching log lines"}
}
