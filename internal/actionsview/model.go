// Package actionsview manages the filtered Actions list and its pinned run
// while browsing jobs. It has no dependency on terminal input or rendering.
package actionsview

import (
	"slices"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

// Model starts at the run list. Its zero value is ready for Apply.
type Model struct {
	list
	parent *list
}

type Row struct {
	WorkflowID, ID                          int64
	Attempt                                 int
	Name, Branch, Event, Status, Conclusion string
	Created, Started                        time.Time
	Duration                                func(time.Time) time.Duration
	State                                   review.Filter
}

type list struct {
	all           []Row
	Rows          []Row
	Index         int
	Missing       bool
	Err           error
	Query         string
	Editing       bool
	originalQuery string
	originalID    int64
	completedJobs bool
}

func (m *Model) Total() int { return len(m.all) }

// CompletedJobs checks the entire pinned run, including filtered-out jobs.
func (m *Model) CompletedJobs() bool {
	parent := m.Parent()
	return parent != nil && parent.Status == "completed" && m.Err == nil && m.completedJobs
}

func (m *Model) Running() bool {
	return slices.ContainsFunc(m.Rows, func(r Row) bool { return r.Status == "in_progress" })
}

// Parent returns the pinned run while browsing jobs, or nil on the run list.
func (m *Model) Parent() *Row {
	if m.parent == nil {
		return nil
	}
	return &m.parent.Rows[m.parent.Index]
}

func (m *Model) OpenJobs() {
	if _, ok := m.Selected(); !ok || m.parent != nil {
		return
	}
	parent := m.list
	m.parent, m.list = &parent, list{}
}

func (m *Model) Back() bool {
	if m.parent == nil {
		return false
	}
	m.list, m.parent = *m.parent, nil
	return true
}

func (m *Model) Select(index int) {
	if index >= 0 && index < len(m.Rows) {
		m.Index, m.Missing = index, false
	}
}

func (m *Model) Move(offset int) {
	if offset == 0 || len(m.Rows) == 0 {
		return
	}
	if m.Missing && offset == 1 {
		offset = 0
	}
	m.Select(max(0, min(len(m.Rows)-1, m.Index+offset)))
}

func (m *Model) BeginSearch() {
	row, _ := m.Selected()
	m.Editing, m.originalQuery, m.originalID = true, m.Query, row.ID
}

func (m *Model) SetQuery(query string) {
	id := m.originalID
	if !m.Editing {
		row, _ := m.Selected()
		id = row.ID
	}
	m.Query = query
	m.filter(id, false)
}

func (m *Model) EndSearch(restore bool) {
	m.Editing = false
	if restore {
		m.Query = m.originalQuery
		m.filter(m.originalID, true)
	}
}

func (l *list) Selected() (Row, bool) {
	if l.Missing || l.Index >= len(l.Rows) {
		return Row{}, false
	}
	return l.Rows[l.Index], true
}

var actionAliases = map[string]string{
	"success": "成功", "failure": "失敗", "cancelled": "キャンセル", "skipped": "スキップ",
	"in_progress": "実行中", "queued": "待機中", "timed_out": "タイムアウト",
}

func (row Row) matches(terms []string) bool {
	if len(terms) == 0 {
		return true
	}
	result := row.Conclusion
	if result == "" {
		result = row.Status
	}
	name, branch := strings.ToLower(row.Name), strings.ToLower(row.Branch)
	status := strings.ToLower(result + " " + actionAliases[result])
	event := strings.ToLower(row.Event)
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
func (l *list) filter(id int64, refresh bool) {
	terms := strings.Fields(strings.ToLower(l.Query))
	l.Rows = l.Rows[:0]
	l.Index = 0
	found := false
	for _, row := range l.all {
		if !row.matches(terms) {
			continue
		}
		if row.ID == id {
			l.Index = len(l.Rows)
			found = true
		}
		l.Rows = append(l.Rows, row)
	}
	if refresh && id != 0 && !found {
		l.Missing = true
	}
}

func runRow(r review.RepositoryRun) Row {
	return Row{
		ID: r.ID, WorkflowID: r.WorkflowID, Attempt: r.Attempt,
		Name: r.Name, Branch: r.Branch, Event: r.Event,
		Status: r.Status, Conclusion: r.Conclusion,
		Created: r.Created, Started: r.Started, Duration: r.Duration, State: r.State(),
	}
}

// Apply keeps the last successful list on errors and pins selection by ID.
func (m *Model) Apply(result Result) {
	m.Err = result.Err
	if m.Err != nil {
		return
	}
	if r := result.parent; r != nil {
		if m.parent == nil {
			m.Err = review.ErrActionChanged
			return
		}
		parent, ok := m.parent.Selected()
		if !ok || parent.ID != r.ID {
			m.Err = review.ErrActionChanged
			return
		}
		m.parent.Rows[m.parent.Index] = runRow(*r)
		for i, row := range m.parent.all {
			if row.ID == r.ID {
				m.parent.all[i] = runRow(*r)
				break
			}
		}
	}
	old, _ := m.Selected()
	m.all = m.all[:0]
	for _, r := range result.Runs {
		m.all = append(m.all, runRow(r))
	}
	m.completedJobs = len(result.Jobs) > 0
	for _, j := range result.Jobs {
		m.completedJobs = m.completedJobs && j.Status == "completed"
		m.all = append(m.all, Row{
			ID: j.ID, Name: j.Name, Status: j.Status, Conclusion: j.Conclusion,
			Created: j.Created, Started: j.Started, Duration: j.Duration, State: j.State(),
		})
	}
	m.filter(old.ID, true)
}
