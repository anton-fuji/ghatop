package reviewui

import (
	"fmt"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) prTitleRows(pr review.PR, width int) []string {
	prefix := fmt.Sprintf("#%d  ", pr.Number)
	title := prefix + pr.Title
	titleWidth := width - len(prefix)
	if !a.detailFocus || a.height < 12 || titleWidth < 8 || screen.TextWidth(title) <= width {
		return []string{title}
	}
	rows := screen.WrapWords(pr.Title, titleWidth)
	rows[0] = prefix + rows[0]
	if len(rows) > 1 {
		rows[1] = strings.Repeat(" ", len(prefix)) + rows[1]
	}
	if len(rows) > 2 {
		rows[1] += "…"
		return rows[:2]
	}
	return rows
}

func (a *app) prHeaderHeight(titleLines int) int {
	if a.detailFocus && a.height < 16 && titleLines > 1 {
		return titleLines + 2
	}
	return titleLines + 3
}

func (a *app) drawPRHeader(c *screen.Canvas, x, y, width, height int, pr review.PR) int {
	textWidth := width - 4
	titleRows := a.prTitleRows(pr, textWidth)
	number := fmt.Sprintf("#%d", pr.Number)
	for i, line := range titleRows {
		if i == height {
			return height
		}
		c.Text(x+2, y+i, textWidth, line, style(ink, base, true))
		if i == 0 && screen.TextWidth(number) <= textWidth {
			c.Text(x+2, y, len(number), number, style(link, base, true))
		}
	}
	i := len(titleRows)
	if i < height {
		a.drawPRStatus(c, x+2, y+i, textWidth, pr)
	}
	headerHeight := a.prHeaderHeight(i)
	underline := headerHeight > i+2 && i+2 < height
	activeX, activeWidth := 0, 0
	if i+1 < height {
		activeX, activeWidth = a.drawTabs(c, x+1, y+i+1, width-2, underline)
	}
	if underline {
		horizontal(c, x+2, y+i+2, textWidth, rule, base)
		c.Text(activeX, y+i+2, activeWidth, strings.Repeat("━", activeWidth), style(tabKeyFG, base, true))
	}
	return min(height, headerHeight)
}

func (a *app) drawPRStatus(c *screen.Canvas, x, y, width int, pr review.PR) {
	state := pr.State()
	author := ""
	if pr.Author != "" {
		author = "@" + pr.Author
	}
	decision := a.prReviewLabel(pr, false)
	label := "CI " + stateLabel(a, state)
	if screen.TextWidth(author+"  "+decision+"  "+label)+2 > width {
		decision = a.prReviewLabel(pr, true)
	}
	if screen.TextWidth(author+"  "+decision+"  "+label)+2 > width {
		label = a.compactCILabel(state)
	}
	ciWidth := screen.TextWidth(label) + 2
	if width < ciWidth {
		return
	}
	ciX := x + width - ciWidth
	c.Fill(ciX-1, y, ciWidth+1, 1, style(ink, chrome, false))
	c.Text(ciX, y, 1, stateMark(state), style(stateColor(state), chrome, true))
	c.Text(ciX+2, y, ciWidth-2, label, style(stateColor(state), chrome, true))

	available := max(0, ciX-x-1)
	if author == "" {
		c.Text(x, y, available, decision, style(muted, base, false))
		return
	}
	authorWidth := min(screen.TextWidth(author), max(1, available-screen.TextWidth(decision)-1))
	authorWidth = min(authorWidth, available)
	c.Text(x, y, authorWidth, author, style(ink, base, false))
	decisionX := x + authorWidth + 1
	c.Text(decisionX, y, available-authorWidth-1, decision, style(muted, base, false))
	if pr.Head != "" && pr.Base != "" && width >= 72 && !a.branchInBorder() {
		branchX := decisionX + screen.TextWidth(decision) + 3
		c.Text(branchX, y, ciX-branchX-3, pr.Head+" → "+pr.Base, style(muted, base, false))
	}
}

func (a *app) compactCILabel(state review.Filter) string {
	switch state {
	case review.Failing:
		return a.tr("失敗", "fail")
	case review.Passing:
		return a.tr("成功", "pass")
	default:
		return a.tr("未確定", "wait")
	}
}

func (a *app) prReviewLabel(pr review.PR, compact bool) string {
	if pr.Draft {
		return a.tr("下書き", "Draft")
	}
	if pr.ReviewDecision == "" {
		return a.tr("オープン", "Open")
	}
	if compact {
		switch pr.ReviewDecision {
		case "REVIEW_REQUIRED":
			return a.tr("要レビュー", "Review due")
		case "CHANGES_REQUESTED":
			return a.tr("変更依頼", "Changes req.")
		}
	}
	return a.reviewState(pr.ReviewDecision)
}

func (a *app) drawTitleSheet(c *screen.Canvas, x, y, width, height int) {
	pr, ok := a.selectedPR()
	if !ok || height < 2 {
		return
	}
	heading := fmt.Sprintf("%s  #%d", a.tr("PRタイトル", "PR title"), pr.Number)
	a.pane(c, x, y, width, heading, true)
	lines := screen.WrapWords(pr.Title, width-4)
	available := height - 2
	a.titleTop = min(a.titleTop, max(0, len(lines)-available))
	for i, line := range lines[a.titleTop:min(len(lines), a.titleTop+available)] {
		c.Text(x+2, y+2+i, width-4, line, style(ink, base, true))
	}
	c.Text(x+width-2, y, 1, scrollIndicator(a.titleTop, len(lines), available), style(link, chrome, true))
}
