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
	lastAttempt, retryAfter time.Time
	op                      operation
	open                    bool
	pending                 <-chan actionsview.Result
	cancel                  context.CancelFunc
}

// Start the repository request independently of the PR list. PR access
// and Actions access can differ, and a large PR list may take much longer.
func (a *app) startRuns(ctx context.Context) {
	if a.StartOnPRs || a.View.Scope != "all" || a.View.Source != "github" || a.Sources["github"] != nil {
		return
	}
	a.runs.open = true
	a.refreshRuns(ctx)
}

func (s *runsState) stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.pending = nil
}

func (a *app) canRefreshRuns(now time.Time) bool {
	s := &a.runs
	return (s.op.stage == opClosed || s.op.stage == opResult) && a.View.Source == "github" && a.Sources["github"] == nil && s.pending == nil && !a.poll.limited(now)
}

func (a *app) refreshRuns(ctx context.Context) {
	if !a.canRefreshRuns(time.Now()) {
		return
	}
	s := &a.runs
	var parent actionsview.Row
	if run := s.Parent(); run != nil {
		parent = *run
	}
	ch := make(chan actionsview.Result, 1)
	req, cancel := context.WithTimeout(ctx, 30*time.Second)
	s.pending, s.cancel = ch, cancel
	if a.WatchCI == 0 {
		a.poll.next = time.Time{}
	}
	view := a.View
	go func() {
		defer cancel()
		ch <- actionsview.Load(req, view, parent)
	}()
}

func (a *app) acceptRuns(result actionsview.Result) {
	a.runs.stop()
	a.runs.Apply(result)
	now := time.Now()
	a.runs.lastAttempt = now
	a.runs.retryAfter = time.Time{}
	if a.runs.Err == nil {
		a.syncState.runsUpdated = now
	}
	if a.WatchCI == 0 && a.runs.open {
		a.scheduleSync(now, a.runs.Err)
	} else if a.runs.Err != nil {
		a.poll.throttle(now, a.runs.Err)
		a.runs.retryAfter = now.Add(2 * a.RefreshInterval)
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
	if a.prompt == commandPrompt {
		var execute bool
		key, execute = a.dispatchCommand(key)
		if !execute {
			return false
		}
	} else if key != 27 {
		key = a.normalKey(key)
	} else {
		a.prefix = 0
	}
	row, selected := s.Selected()
	switch key {
	case ':', 16:
		a.openPrompt(commandPrompt, "")
	case '\t':
		s.stop()
		s.Back()
		s.open = false
	case showRuns:
		s.stop()
		s.Back()
		a.refreshRuns(ctx)
	case clearSearch:
		s.SetQuery("")
	case toggleSync:
		a.setSync("toggle")
	case toggleLanguage:
		a.toggleLocale()
	case showAPI:
		a.quota.open = true
		a.requestQuota(ctx, true)
	case showTimeline:
		a.panel = activityPanel{kind: showTimeline}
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

func (s *runsState) visibleRange(height int) (int, int) {
	page := max(0, height-6)
	start := max(0, min(len(s.Rows)-page, s.Index-page/2))
	return start, min(len(s.Rows), start+page)
}

// The clock only redraws local data. It never schedules an API request.
func (s *runsState) clockDelay(now time.Time, width, height int) time.Duration {
	if !s.open || height < 9 || width < 22 {
		return 0
	}
	start, end := s.visibleRange(height)
	var next time.Duration
	for _, row := range s.Rows[start:end] {
		if row.Started.IsZero() || (row.Status != "in_progress" && width-6 < actionDateMin) {
			continue
		}
		age := max(0, now.Sub(row.Started))
		unit := ageUnit(age)
		if row.Status == "in_progress" {
			unit = time.Second
		}
		if d := unit - age%unit; next == 0 || d < next {
			next = d
		}
	}
	return next
}
