package reviewui

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/anton-fuji/ghatop/review"
)

type runsResult struct {
	rows []review.RepositoryRun
	jobs []review.RepositoryJob
	err  error
}

// The run list stays pinned while drilling into a job and its log.
type runsState struct {
	op                operation
	open, initialized bool
	actionList
	parent  *actionList
	pending <-chan runsResult
	cancel  context.CancelFunc
}

type actionRow struct {
	workflowID                              int64
	attempt                                 int
	id                                      int64
	name, branch, event, status, conclusion string
	created                                 time.Time
	duration                                func(time.Time) time.Duration
	state                                   review.Filter
}

type actionList struct {
	all, rows     []actionRow
	index         int
	missing       bool
	err           error
	query         string
	editing       bool
	originalQuery string
	originalID    int64
}

func (l *actionList) selected() (actionRow, bool) {
	if l.missing || l.index >= len(l.rows) {
		return actionRow{}, false
	}
	return l.rows[l.index], true
}

var actionAliases = map[string]string{
	"success": "成功", "failure": "失敗", "cancelled": "キャンセル", "skipped": "スキップ",
	"in_progress": "実行中", "queued": "待機中", "timed_out": "タイムアウト",
}

func (row actionRow) matches(terms []string) bool {
	if len(terms) == 0 {
		return true
	}
	result := row.conclusion
	if result == "" {
		result = row.status
	}
	name, branch := strings.ToLower(row.name), strings.ToLower(row.branch)
	status := strings.ToLower(result + " " + actionAliases[result])
	event := strings.ToLower(row.event)
	for _, term := range terms {
		field, value, qualified := strings.Cut(term, ":")
		if !qualified {
			field = ""
		}
		switch field {
		case "workflow", "job":
			if !strings.Contains(name, value) {
				return false
			}
		case "branch":
			if !strings.Contains(branch, value) {
				return false
			}
		case "status":
			if !strings.Contains(status, value) {
				return false
			}
		default:
			if !strings.Contains(name, term) && !strings.Contains(branch, term) && !strings.Contains(status, term) && !strings.Contains(event, term) {
				return false
			}
		}
	}
	return true
}

// A refresh may hide a row through a changed conclusion or the 30-run limit.
// Never silently retarget an action to the replacement row.
func (l *actionList) filter(id int64, refresh bool) {
	terms := strings.Fields(strings.ToLower(l.query))
	l.rows = l.rows[:0]
	l.index = 0
	found := false
	for _, row := range l.all {
		if !row.matches(terms) {
			continue
		}
		if row.id == id {
			l.index = len(l.rows)
			found = true
		}
		l.rows = append(l.rows, row)
	}
	if refresh && id != 0 && !found {
		l.missing = true
	}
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
	var runID int64
	if s.parent != nil {
		runID = s.parent.rows[s.parent.index].id
	}
	ch := make(chan runsResult, 1)
	req, cancel := context.WithTimeout(ctx, 30*time.Second)
	s.pending, s.cancel = ch, cancel
	view := a.View
	go func() {
		defer cancel()
		var result runsResult
		if runID != 0 {
			result.jobs, result.err = review.LoadRunJobs(req, view, runID)
		} else {
			result.rows, result.err = review.RecentRuns(req, view)
		}
		ch <- result
	}()
}

func (a *app) acceptRuns(result runsResult) {
	s := &a.runs
	s.stop()
	s.err = result.err
	if s.err != nil {
		a.poll.throttle(time.Now(), s.err)
		return
	}
	old, _ := s.selected()
	s.all = s.all[:0]
	for _, r := range result.rows {
		s.all = append(s.all, actionRow{id: r.ID, workflowID: r.WorkflowID, attempt: r.Attempt, name: r.Name, branch: r.Branch, event: r.Event, status: r.Status, conclusion: r.Conclusion, created: r.Created, duration: r.Duration, state: r.State()})
	}
	for _, j := range result.jobs {
		s.all = append(s.all, actionRow{id: j.ID, name: j.Name, status: j.Status, conclusion: j.Conclusion, created: j.Created, duration: j.Duration, state: j.State()})
	}
	s.filter(old.id, true)
}

func (l *actionList) searchKey(key rune) {
	switch key {
	case 27:
		l.editing = false
		l.query = l.originalQuery
		l.filter(l.originalID, true)
		return
	case '\r', '\n':
		l.editing = false
		return
	case 21:
		l.query = ""
	case 8, 127:
		if l.query != "" {
			r := []rune(l.query)
			l.query = string(r[:len(r)-1])
		}
	default:
		if !unicode.IsPrint(key) || len(l.query) >= 500 {
			return
		}
		l.query += string(key)
	}
	l.filter(l.originalID, false)
}

func (a *app) runsKey(ctx context.Context, key rune) bool {
	s := &a.runs
	if s.op.stage != opClosed {
		a.operationKey(ctx, key)
		return false
	}
	if s.editing {
		s.searchKey(key)
		return false
	}
	if key != 27 {
		key = a.normalKey(key)
	} else {
		a.prefix = 0
	}
	row, selected := s.selected()
	switch key {
	case 'a':
		a.beginOperation()
	case '?':
		a.helpOpen, a.helpTop = true, 0
	case 'q':
		return true
	case '/':
		s.editing, s.originalQuery, s.originalID = true, s.query, row.id
	case 27, 'h':
		if key == 27 && s.query != "" {
			s.query = ""
			s.filter(row.id, false)
			break
		}
		s.stop()
		if s.parent != nil {
			s.actionList, s.parent = *s.parent, nil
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
		if s.parent == nil {
			parent := s.actionList
			s.parent, s.actionList = &parent, actionList{}
			a.refreshRuns(ctx)
		} else {
			run := s.parent.rows[s.parent.index]
			a.openRunLog(review.Check{RunID: run.id, JobID: row.id, Name: row.name, Workflow: run.name, State: row.state, Outcome: row.conclusion})
		}
	default:
		offset := scrollOffset(key, max(1, min(30, a.height-7)))
		if offset != 0 && len(s.rows) > 0 {
			if s.missing && offset == 1 {
				offset = 0
			}
			s.index = max(0, min(len(s.rows)-1, s.index+offset))
			s.missing = false
		}
	}
	return false
}

func (s *runsState) ticking() bool {
	return s.open && slices.ContainsFunc(s.rows, func(r actionRow) bool { return r.status == "in_progress" })
}
