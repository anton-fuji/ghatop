package reviewui

import (
	"context"
	"time"
	"unicode"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/review"
)

type runsState struct {
	actionsview.Model
	op                operation
	open, initialized bool
	pending           <-chan actionsview.Result
	cancel            context.CancelFunc
}

// Defer the empty-repository fallback while a startup prompt or help is in use.
func (a *app) openInitialRuns() bool {
	if a.runs.initialized || a.View.Source != "github" || a.Sources["github"] != nil || a.lastRefresh.IsZero() {
		return false
	}
	if a.View.Scope != "all" || len(a.prs) > 0 {
		a.runs.initialized = true
		return false
	}
	if a.prompt != noPrompt || a.helpOpen || a.quota.open || a.panel.kind != 0 {
		return false
	}
	a.runs.initialized, a.runs.open = true, true
	return true
}

func (s *runsState) stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.pending = nil
}

func (a *app) refreshRuns(ctx context.Context) {
	s := &a.runs
	if (s.op.stage != opClosed && s.op.stage != opResult) || a.View.Source != "github" || a.Sources["github"] != nil || s.pending != nil || a.poll.limited(time.Now()) {
		return
	}
	var parent actionsview.Row
	if run := s.Parent(); run != nil {
		parent = *run
	}
	ch := make(chan actionsview.Result, 1)
	req, cancel := context.WithTimeout(ctx, 30*time.Second)
	s.pending, s.cancel = ch, cancel
	view := a.View
	go func() {
		defer cancel()
		ch <- actionsview.Load(req, view, parent)
	}()
}

func (a *app) acceptRuns(result actionsview.Result) {
	a.runs.stop()
	a.runs.Apply(result)
	if result.Err != nil {
		a.poll.throttle(time.Now(), result.Err)
	}
}

func (s *runsState) searchKey(key rune) {
	switch key {
	case 27, '\r', '\n':
		s.EndSearch(key == 27)
	case 21:
		s.SetQuery("")
	case 8, 127:
		if s.Query != "" {
			r := []rune(s.Query)
			s.SetQuery(string(r[:len(r)-1]))
		} else {
			s.SetQuery("")
		}
	default:
		if unicode.IsPrint(key) && len(s.Query) < 500 {
			s.SetQuery(s.Query + string(key))
		}
	}
}

func (a *app) runsKey(ctx context.Context, key rune) bool {
	s := &a.runs
	if s.op.stage != opClosed {
		a.operationKey(ctx, key)
		return false
	}
	if s.Editing {
		s.searchKey(key)
		return false
	}
	if key != 27 {
		key = a.normalKey(key)
	} else {
		a.prefix = 0
	}
	row, selected := s.Selected()
	switch key {
	case 'a':
		a.beginOperation()
	case '?':
		a.helpOpen, a.helpTop = true, 0
	case 'q':
		return true
	case '/':
		s.BeginSearch()
	case 27, 'h':
		if key == 27 && s.Query != "" {
			s.SetQuery("")
			break
		}
		s.stop()
		if s.Back() {
			a.refreshRuns(ctx)
		} else {
			s.open = false
		}
	case 'r':
		a.refreshRuns(ctx)
	case 'o', 'y':
		if selected {
			a.startLink(ctx, key)
		}
	case '\r', '\n', 'l':
		if !selected || a.poll.limited(time.Now()) {
			break
		}
		s.stop()
		if run := s.Parent(); run == nil {
			s.OpenJobs()
			a.refreshRuns(ctx)
		} else {
			a.openRunLog(review.Check{RunID: run.ID, JobID: row.ID, Name: row.Name, Workflow: run.Name, State: row.State, Outcome: row.Conclusion})
		}
	default:
		s.Move(scrollOffset(key, max(1, min(30, a.height-7))))
	}
	return false
}

func (s *runsState) ticking() bool {
	return s.open && s.Running()
}
