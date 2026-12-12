package reviewui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) pane(c *screen.Canvas, x, y, w int, title string, focused bool) {
	fg := muted
	if focused {
		fg = link
	}
	c.Fill(x, y, w, 1, style(fg, chrome, false))
	c.Text(x+2, y, w-4, title, style(fg, chrome, true))
}

func (a *app) drawList(c *screen.Canvas, x, y, w, height int, prs []review.PR) {
	filter := "CI: " + stateLabel(a, a.View.Filter)
	hint := a.tr("f 絞込", "f Filter")
	if a.query != "" {
		filter = a.tr("検索 ", "Find ") + a.query
		hint = ":noh"
	}
	a.pane(c, x, y, w, filter, !a.detailFocus)
	hintWidth := screen.TextWidth(hint)
	if w >= screen.TextWidth(filter)+hintWidth+7 {
		c.Text(x+w-hintWidth-2, y, hintWidth, hint, style(muted, chrome, false))
	}
	if len(prs) == 0 {
		if !a.loading {
			c.Text(x+2, y+1, w-4, a.tr("該当するPRがありません", "No matching pull requests"), style(ink, base, false))
			if height >= 3 && a.query != "" {
				c.Text(x+2, y+2, w-4, a.tr(":noh で検索を解除", ":noh Clear the search"), style(link, base, false))
			}
		}
		return
	}
	index := slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == a.selected })
	page, stride := a.listPage(), a.listRowHeight()
	a.listTop = min(a.listTop, max(0, len(prs)-page))
	if index < a.listTop {
		a.listTop = max(index, 0)
	}
	if index >= a.listTop+page {
		a.listTop = index - page + 1
	}
	end := min(len(prs), a.listTop+page)
	for i, pr := range prs[a.listTop:end] {
		a.drawPRListRow(c, x, y+1+i*stride, w, stride, pr)
	}
	if len(prs) > page {
		rangeLabel := fmt.Sprintf("%s  %d–%d / %d", scrollIndicator(a.listTop, len(prs), page), a.listTop+1, end, len(prs))
		c.Text(x+2, y+height-1, w-4, rangeLabel, style(muted, base, false))
	}
}

func (a *app) drawPRListRow(c *screen.Canvas, x, y, w, stride int, pr review.PR) {
	bg := base
	selected := pr.Number == a.selected
	if selected {
		bg = selectionBG
		c.Fill(x, y, w, stride, style(ink, bg, false))
		for i := 0; i < stride; i++ {
			c.Text(x, y+i, 1, "▎", style(link, bg, true))
		}
	}
	state := pr.State()
	c.Text(x+2, y, 1, stateMark(state), style(stateColor(state), bg, true))

	number := fmt.Sprintf("#%d", pr.Number)
	title, titleWidth := pr.Title, w-5
	cardNumber := stride == 2 && w >= 38
	if cardNumber {
		numberWidth := len(number)
		titleWidth -= numberWidth + 2
		c.Text(x+w-numberWidth-1, y, numberWidth, number, style(muted, bg, true))
	} else if stride == 1 {
		title = number + "  " + title
	}
	c.Text(x+4, y, titleWidth, title, style(ink, bg, selected))
	if stride == 1 {
		return
	}

	meta := number
	if cardNumber {
		meta = ""
	}
	if pr.Author != "" {
		if meta != "" {
			meta += "  "
		}
		meta += "@" + pr.Author
	}
	if reviewLabel := a.prReviewLabel(pr, true); reviewLabel != "" && (pr.Draft || pr.ReviewDecision != "") {
		if meta != "" {
			meta += "  ·  "
		}
		meta += reviewLabel
	}
	if meta == "" {
		meta = stateLabel(a, state)
	}
	c.Text(x+4, y+1, w-5, meta, style(muted, bg, false))
}

func (a *app) drawCICounts(c *screen.Canvas, width, headingWidth int) {
	if len(a.prs) == 0 {
		return
	}
	counts := map[review.Filter]int{}
	for _, pr := range a.prs {
		counts[pr.State()]++
	}
	states := []review.Filter{review.Failing, review.Pending, review.Passing}
	var segments []string
	barWidth := 0
	if width >= 90 {
		barWidth = min(12, len(a.prs))
	}
	totalWidth := 2
	if barWidth > 0 {
		totalWidth += barWidth + 2
	}
	for _, state := range states {
		text := fmt.Sprintf("%s%d", stateMark(state), counts[state])
		segments = append(segments, text)
		totalWidth += 2 + screen.TextWidth(text)
	}
	x := width - 2 - totalWidth
	if x < headingWidth+4 {
		return
	}
	c.Text(x, 1, 2, "CI", style(muted, chrome, true))
	x += 2
	if barWidth > 0 {
		x += 2
		countSoFar, cellsSoFar := 0, 0
		for _, state := range states {
			countSoFar += counts[state]
			cells := countSoFar*barWidth/len(a.prs) - cellsSoFar
			c.Text(x+cellsSoFar, 1, cells, strings.Repeat("━", cells), style(stateColor(state), chrome, true))
			cellsSoFar += cells
		}
		x += barWidth
	}
	for i, segment := range segments {
		x += 2
		segmentWidth := screen.TextWidth(segment)
		c.Text(x, 1, segmentWidth, segment, style(stateColor(states[i]), chrome, true))
		x += segmentWidth
	}
}
