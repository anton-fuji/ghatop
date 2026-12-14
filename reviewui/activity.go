package reviewui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Track observations, not authorship. A new head after delivery need not
// have been pushed by the recipient.
type ciEvent struct {
	at    time.Time
	pr    int
	sha   string
	label message
}
type ciActivity struct {
	events   []ciEvent
	tracking map[int]bool
}

func (t *ciActivity) add(n int, sha string, label message) {
	if len(t.events) == 100 {
		copy(t.events, t.events[1:])
		t.events = t.events[:99]
	}
	t.events = append(t.events, ciEvent{time.Now(), n, sha, label})
}

func (t *ciActivity) observe(before, after []review.PR) {
	prev := make(map[int]review.PR, len(before))
	for _, p := range before {
		prev[p.Number] = p
	}
	next := make(map[int]bool)
	for _, p := range after {
		old, found := prev[p.Number]
		state := p.State()
		tracked := t.tracking[p.Number]
		if !tracked && state != review.Failing {
			continue
		}
		changed := found && p.HeadOID != "" && old.HeadOID != p.HeadOID
		if changed && tracked {
			t.add(p.Number, p.HeadOID, message{"新しいコミット", "New commit"})
		}
		if !tracked || !found || changed || state != old.State() {
			switch state {
			case review.Failing:
				t.add(p.Number, p.HeadOID, message{"× CI失敗", "× CI failed"})
			case review.Pending:
				t.add(p.Number, p.HeadOID, message{"○ CI待機・実行中", "○ CI pending"})
			case review.Passing:
				t.add(p.Number, p.HeadOID, message{"✓ CI復旧", "✓ Recovered"})
			}
		}
		if state != review.Passing {
			next[p.Number] = true
		}
	}
	t.tracking = next
}

func (t *ciActivity) delivery(failures []review.CIFailure, label message) {
	seen := map[int]bool{}
	for _, f := range failures {
		if !seen[f.PRNumber] {
			t.add(f.PRNumber, f.HeadOID, label)
			seen[f.PRNumber] = true
		}
	}
}

type activityPanel struct {
	kind     rune
	top      int
	snapshot string
}

type failureSummary struct {
	PR       int    `json:"pr,omitempty"`
	SHA      string `json:"head_sha,omitempty"`
	Workflow string `json:"workflow,omitempty"`
	Job      string `json:"job"`
	Run      int64  `json:"run_id,omitempty"`
	JobID    int64  `json:"job_id,omitempty"`
	Step     string `json:"failed_step,omitempty"`
	Location string `json:"location,omitempty"`
	LastPass int64  `json:"baseline_run_id,omitempty"`
	LastJob  int64  `json:"baseline_job_id,omitempty"`
	History  string `json:"recent_results_oldest_first,omitempty"`
}

// The preview is a snapshot. Never include raw log lines or start a fetch
// merely because the user opened it.
func (a *app) failureSnapshot() string {
	failures := a.selectedFailures()
	if v := a.jobLog; v != nil && v.repository && v.target().Check.State == review.Failing {
		failures = []review.CIFailure{v.target()}
	}
	report := struct {
		Repo     string           `json:"repo"`
		Failures []failureSummary `json:"failures"`
	}{Repo: a.View.Repo}
	for _, f := range failures {
		c := f.Check
		entry := failureSummary{PR: f.PRNumber, SHA: f.HeadOID, Workflow: c.Workflow, Job: c.Name, Run: c.RunID, JobID: c.JobID, Step: f.FailedStep, LastPass: f.BaselineRunID, LastJob: f.BaselineJobID}
		if v := a.jobLog; v != nil {
			if v.original != nil {
				v = v.original
			}
			log := a.pages[v.key()].log
			entry.Step = log.FailedStep
			for _, i := range v.errors {
				if i >= 0 && i < len(log.Lines) {
					entry.Location = review.JobLogLocation(log.Lines[i])
					if entry.Location != "" {
						break
					}
				}
			}
		}
		if f.PRNumber > 0 {
			base := historyBase(f.PRNumber, review.Workflow{RunID: c.RunID, Name: c.Workflow})
			runs := a.pages[base].history.Runs
			for _, trend := range historyTrends(runs) {
				if trend.name != c.Name {
					continue
				}
				entry.History = string(trend.marks)
				var prior int64
				for i, r := range runs {
					if r.ID == c.RunID {
						if entry.LastPass == 0 {
							entry.LastPass = prior
						}
						break
					}
					if trend.marks[i] == '✓' {
						prior = r.ID
					}
				}
			}
		}
		report.Failures = append(report.Failures, entry)
	}
	if len(report.Failures) == 0 {
		return ""
	}
	data, _ := json.MarshalIndent(report, "", "  ")
	return string(data)
}

func (a *app) activityKey(ctx context.Context, key rune) {
	panel := &a.panel
	switch key {
	case 27, 'q', 'h':
		a.panel = activityPanel{}
		a.prefix = 0
	case 'y':
		if panel.kind == showContext && panel.snapshot != "" && a.linkResult == nil {
			a.launchLink(ctx, 'y', githubLink{url: panel.snapshot, label: "JSON"})
		}
	default:
		panel.top = max(0, panel.top+scrollOffset(a.normalKey(key), max(1, a.height-6)))
	}
}

func (a *app) drawActivity(c *screen.Canvas) {
	w, h := c.Size()
	width, height := min(82, w-2), min(24, h-3)
	x, y := a.popupPosition(c, width, height)
	title, hint := a.tr("CIの経過", "CI timeline"), "jk gg/G Esc"
	page := height - 3
	var rows []string
	if a.panel.kind == showContext {
		title = a.tr("失敗情報", "CI context")
		if a.panel.snapshot != "" {
			hint = "jk y JSON Esc"
			for _, line := range strings.Split(a.panel.snapshot, "\n") {
				rows = append(rows, screen.WrapText(line, width-4)...)
			}
		} else {
			rows = screen.WrapWords(a.tr("共有できる失敗がありません", "No failure selected"), width-4)
		}
	} else {
		for i := len(a.activity.events) - 1; i >= 0; i-- {
			e := a.activity.events[i]
			sha := fmt.Sprintf("%.7s", e.sha)
			line := fmt.Sprintf("%s #%d %s %s", e.at.Format("15:04:05"), e.pr, a.label(e.label), sha)
			rows = append(rows, screen.WrapWords(line, width-4)...)
		}
		if len(rows) == 0 {
			rows = screen.WrapWords(a.tr("起動後のCI失敗はありません", "No CI failures observed this session"), width-4)
		}
	}
	a.panel.top = min(a.panel.top, max(0, len(rows)-page))
	drawPopupFrame(c, x, y, width, height, title, scrollIndicator(a.panel.top, len(rows), page))
	for i, line := range rows[a.panel.top:min(len(rows), a.panel.top+page)] {
		c.Text(x+2, y+1+i, width-4, line, style(ink, popupBG, false))
	}
	c.Text(x+2, y+height-2, width-4, hint, style(link, popupBG, true))
}
