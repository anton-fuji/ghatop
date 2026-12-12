package reviewui

import (
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type detailLine struct {
	text     string
	action   string
	fg       int
	bold     bool
	mark     review.Filter
	outcome  string
	job      bool
	selected bool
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
	drawDetailRows(c, x, y, w, height, a.detailLines(pr), &a.detailTop)
}

func drawDetailRows(c *screen.Canvas, x, y, w, height int, lines []detailLine, top *int) {
	*top = min(*top, max(0, len(lines)-height))
	for i, line := range lines[*top:min(len(lines), *top+height)] {
		row := y + i
		if line.job || line.mark != "" {
			mark, color := jobMark(review.Job{State: line.mark, Outcome: line.outcome})
			bg := base
			if line.selected {
				bg = selectionBG
				c.Fill(x+1, row, w-2, 1, style(ink, bg, false))
				c.Text(x+1, row, 1, "›", style(link, bg, true))
			}
			c.Text(x+2, row, 1, mark, style(color, bg, true))
			textWidth := w - 6
			if actionWidth := screen.TextWidth(line.action); w >= 42 && actionWidth > 0 && screen.TextWidth(line.text)+actionWidth+2 <= textWidth {
				textWidth -= actionWidth + 2
				c.Text(x+w-2-actionWidth, row, actionWidth, line.action, style(link, bg, true))
			}
			c.Text(x+4, row, textWidth, line.text, style(line.fg, bg, line.bold || line.selected))
		} else {
			c.Text(x+2, row, w-4, line.text, style(line.fg, base, line.bold))
		}
	}
}

func (a *app) detailLines(pr review.PR) []detailLine {
	lines := a.metadata(pr)
	add := func(label, value string, fg int) {
		if value == "" {
			value = "—"
		}
		lines = append(lines, detailLine{text: label + "  " + value, fg: fg})
	}
	for _, field := range a.View.Details {
		switch field {
		case review.CI:
			lines = append(lines, detailLine{}, detailLine{text: a.tr("チェック", "Checks"), fg: ink, bold: true})
			if len(pr.Checks) == 0 {
				lines = append(lines, detailLine{text: a.tr("チェックなし", "No checks"), fg: muted})
				continue
			}
			lines = append(lines, detailLine{text: a.checkSummary(pr.Checks), fg: muted})
			for _, check := range pr.Checks {
				name := check.Name
				if check.Workflow != "" && check.Workflow != name {
					name = check.Workflow + " / " + name
				}
				lines = append(lines, detailLine{text: name, fg: ink, mark: check.State, outcome: check.Outcome})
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
