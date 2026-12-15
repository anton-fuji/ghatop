package reviewui

import (
	"context"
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
			notice := a.failureSelectionIssue()
			if notice == (message{}) {
				notice = message{"共有できる失敗がありません", "No failure selected"}
			}
			rows = screen.WrapWords(a.label(notice), width-4)
		}
	} else {
		for i := len(a.activity.events) - 1; i >= 0; i-- {
			e := a.activity.events[i]
			sha := fmt.Sprintf("%.7s", e.sha)
			source := fmt.Sprintf("#%d", e.pr)
			if e.pr == 0 {
				source = "Actions"
			}
			line := fmt.Sprintf("%s %s %s %s", e.at.Format("15:04:05"), source, a.label(e.label), sha)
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
