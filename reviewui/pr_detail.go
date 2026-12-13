package reviewui

import (
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type detailLine struct {
	stats      *changeStats
	section    bool
	dependency string
	text       string
	action     string
	fg         int
	bold       bool
	mark       review.Filter
	outcome    string
	jobID      string
	failure    string
	job        bool
	selected   bool
	changed    bool
}

func (a *app) drawDetail(c *screen.Canvas, x, y, w, height int) {
	pr, ok := a.selectedPR()
	if !ok {
		a.pane(c, x, y, w, a.tr("PR詳細", "PR details"), a.detailFocus)
		return
	}
	header := a.drawPRHeader(c, x, y, w, height, pr)
	y, height = y+header, height-header
	if height <= 0 {
		return
	}
	switch a.tab {
	case checksTab:
		a.drawChecks(c, x, y, w, height)
		return
	case filesTab:
		a.drawFiles(c, x, y, w, height, pr)
		return
	case conversationTab:
		a.drawConversation(c, x, y, w, height, pr)
		return
	}
	a.drawDetailRows(c, x, y, w, height, a.detailLines(pr), &a.detailTop)
}

func (a *app) drawDetailRows(c *screen.Canvas, x, y, w, height int, lines []detailLine, top *int) {
	*top = min(*top, max(0, len(lines)-height))
	for i, line := range lines[*top:min(len(lines), *top+height)] {
		row := y + i
		if line.stats != nil {
			drawChangeStats(c, x+2, row, w-4, line.stats, line.text)
		} else if line.section {
			c.Text(x+2, row, w-4, line.text, style(link, base, true))
			offset := screen.TextWidth(line.text) + 3
			horizontal(c, x+offset, row, w-offset-2, rule, base)
		} else if line.job || line.mark != "" {
			if line.failure != "" {
				a.mouse.add(x+1, row, w-2, 1, mouseTarget{failure: line.failure})
			}
			if line.jobID != "" {
				a.mouse.add(x+1, row, w-2, 1, mouseTarget{job: line.jobID})
			}
			mark, color := jobMark(review.Job{State: line.mark, Outcome: line.outcome})
			bg := base
			if line.selected {
				bg = selectionBG
				c.Fill(x+1, row, w-2, 1, style(ink, bg, false))
				c.Text(x+1, row, 1, "›", style(link, bg, true))
			}
			c.Text(x+2, row, 1, mark, style(color, bg, true))
			if line.changed {
				c.Text(x+3, row, 1, "✦", style(yellow, bg, true))
				line.bold = true
			}
			textWidth := w - 6
			if actionWidth := screen.TextWidth(line.action); w >= 42 && actionWidth > 0 && screen.TextWidth(line.text)+actionWidth+2 <= textWidth {
				textWidth -= actionWidth + 2
				c.Text(x+6+screen.TextWidth(line.text), row, actionWidth, line.action, style(link, bg, true))
			}
			c.Text(x+4, row, textWidth, line.text, style(line.fg, bg, line.bold || line.selected))
			if line.dependency != "" {
				offset := screen.TextWidth(line.text) - screen.TextWidth(line.dependency)
				c.Text(x+4+offset, row, textWidth-offset, line.dependency, style(muted, bg, false))
			}
		} else {
			c.Text(x+2, row, w-4, line.text, style(line.fg, base, line.bold))
		}
	}
}

func (a *app) detailLines(pr review.PR) []detailLine {
	lines := a.metadata(pr)
	if a.Agent == "auto" {
		lines = append([]detailLine{{text: a.routeLabel(pr), fg: link, bold: true}}, lines...)
	}
	add := func(label, value string, fg int) {
		if value == "" {
			value = "—"
		}
		lines = append(lines, detailLine{text: label + "  " + value, fg: fg})
	}
	for _, field := range a.View.Details {
		switch field {
		case review.CI:
			lines = append(lines, detailLine{}, detailLine{text: a.label(checksLabel), section: true})
			if len(pr.Checks) == 0 {
				lines = append(lines, detailLine{text: a.label(noChecks), fg: muted})
				continue
			}
			lines = append(lines, detailLine{text: a.checkSummary(pr.Checks), fg: muted})
			checks := slices.Clone(pr.Checks)
			slices.SortStableFunc(checks, func(l, r review.Check) int {
				return checkPriority(review.Job{State: l.State, Outcome: l.Outcome}) - checkPriority(review.Job{State: r.State, Outcome: r.Outcome})
			})
			for _, check := range checks {
				name := check.Name
				if check.Workflow != "" && check.Workflow != name {
					name = check.Workflow + " / " + name
				}
				line := detailLine{text: name, fg: ink, bold: check.State == review.Failing, mark: check.State, outcome: check.Outcome, changed: !a.changedChecks[identity(pr.Number, check)].IsZero()}
				if check.State == review.Failing {
					line.failure = review.CIFailure{PRNumber: pr.Number, HeadOID: pr.HeadOID, Check: check}.Key()
				}
				lines = append(lines, line)
			}
		case review.Author:
			add(a.tr("作成者", "Author"), pr.Author, link)
		case review.Reviewers:
			add(a.tr("レビュー担当者", "Reviewers"), strings.Join(pr.Reviewers, ", "), link)
		case review.Branches:
			add(a.tr("ブランチ", "Branches"), pr.Base+" ← "+pr.Head, link)
		case review.URL:
			add("URL", pr.URL, link)
		}
	}
	return append(lines, a.secondaryMetadata(pr)...)
}
