package reviewui

import (
	"fmt"
	"slices"
	"strings"
	"time"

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
	hint := a.bind.prs.hints(a.tr("f 絞込", "f Filter"))
	hidden := len(a.prs) - len(prs)
	if a.query != "" {
		filter = a.tr("検索 ", "Find ") + a.query
		hint = ":noh"
	} else if hidden > 0 && len(prs) > 0 {
		label := a.bind.prs.hints(fmt.Sprintf(a.label(hiddenByFilter), hidden))
		if screen.TextWidth(filter)+screen.TextWidth(label)+7 > w {
			label = a.bind.prs.hints(fmt.Sprintf(a.tr("f 非表示%d", "f %d hidden"), hidden))
		}
		if screen.TextWidth(filter)+screen.TextWidth(label)+7 <= w {
			hint = label
		}
	}
	a.pane(c, x, y, w, filter, !a.detailFocus)
	filterKey := 'f'
	if a.query != "" {
		filterKey = clearSearch
	}
	a.mouse.add(x, y, w, 1, mouseTarget{key: filterKey})
	hintWidth := screen.TextWidth(hint)
	if w >= screen.TextWidth(filter)+hintWidth+7 {
		c.Text(x+w-hintWidth-2, y, hintWidth, hint, style(muted, chrome, false))
	}
	if len(prs) == 0 {
		label, hint := a.emptyPRList(hidden)
		if a.dashboard() {
			center := y + height/2
			if height >= 11 && a.allPassing() {
				center++
				for i, line := range []string{"      ○─●", "  ╭───╯╮ ", " ( •  • )", "  ╰─✓──╯ "} {
					c.Text(x+(w-screen.TextWidth(line))/2, center-5+i, w-4, line, style(green, base, true))
				}
			}
			c.Text(x+(w-screen.TextWidth(label))/2, center, w-4, label, style(ink, base, true))
			if hint == "" {
				hint = a.bind.prs.hints(a.tr("r 再取得", "r Refresh"))
			}
			c.Text(x+(w-screen.TextWidth(hint))/2, center+1, w-4, hint, style(link, base, false))
			return
		}
		c.Text(x+2, y+1, w-4, label, style(ink, base, false))
		if height >= 3 && hint != "" {
			c.Text(x+2, y+2, w-4, hint, style(link, base, false))
		}
		return
	}
	index := slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == a.selected })
	page, stride := a.listLayout(len(prs))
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

func (a *app) emptyPRList(hidden int) (label, hint string) {
	switch {
	case a.lastRefresh.IsZero() && a.poll.limited(time.Now()):
		return a.tr("API制限中", "Rate limited"), a.limitNotice(a.width, time.Now())
	case a.lastRefresh.IsZero():
		if a.loading {
			return a.label(loadingPRs), ""
		}
		if a.refreshIssue.title != (message{}) {
			return a.label(a.refreshIssue.title), a.label(a.refreshIssue.hint)
		}
		return a.tr("PRを取得できません", "Could not load PRs"), a.bind.prs.hints(a.tr("r 再取得", "r Retry"))
	case a.query != "":
		return a.tr("一致するPRがありません", "No matching PRs"), a.tr(":noh 検索を解除", ":noh Clear the search")
	case len(a.prs) == 0:
		if a.View.Source == "github" && a.View.Scope == "requested" {
			return a.tr("レビュー依頼のあるPRなし", "No PRs awaiting review"), a.tr("--scope all で全件", "--scope all for all PRs")
		}
		return a.tr("オープンなPRなし", "No open PRs"), ""
	case a.View.Filter == review.Failing:
		return a.tr("失敗したチェックなし", "No failed checks"), a.bind.prs.hints(fmt.Sprintf(a.tr("f 全件 · %d件非表示", "f Show all · %d hidden"), hidden))
	default:
		return a.tr("絞り込みに該当するPRなし", "No PRs match this filter"), a.bind.prs.hints(fmt.Sprintf(a.label(hiddenByFilter), hidden))
	}
}

func (a *app) drawPRListRow(c *screen.Canvas, x, y, w, stride int, pr review.PR) {
	bg := base
	selected := pr.Number == a.selected
	stride = min(stride, 3)
	a.mouse.add(x, y, w, stride, mouseTarget{pr: pr.Number})
	if selected {
		bg = selectionBG
		c.Fill(x, y, w, stride, style(ink, bg, false))
		for i := 0; i < stride; i++ {
			c.Text(x, y+i, 1, "▎", style(selectionMarker, bg, true))
		}
	}
	state := pr.State()
	mark := stateMark(state)
	if state == review.Pending && slices.ContainsFunc(pr.Checks, a.runningCheck) {
		mark = a.motion.spinner()
	}
	c.Text(x+2, y, 1, mark, style(stateColor(state), bg, true))
	if len(a.changedChecks) > 0 {
		for _, check := range pr.Checks {
			if !a.changedChecks[identity(pr.Number, check)].IsZero() {
				c.Text(x+3, y, 1, "✦", style(yellow, bg, true))
				break
			}
		}
	}

	number := fmt.Sprintf("#%d", pr.Number)
	title, titleWidth := pr.Title, w-5
	cardNumber := stride >= 2 && w >= 38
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
	if a.zoomList() && w >= 76 && pr.Head != "" {
		branch := pr.Head
		if pr.Base != "" {
			branch += " → " + pr.Base
		}
		if screen.TextWidth(meta+branch)+30 <= w {
			meta += "  │  " + branch
		}
	}
	if a.Agent == "auto" {
		route := a.routeLabel(pr)
		if !cardNumber {
			route = number + "  " + route
		}
		if screen.TextWidth(meta+"  ·  "+route) <= w-5 {
			route = meta + "  ·  " + route
		}
		c.Text(x+4, y+1, w-5, route, style(link, bg, false))
		if stride == 3 {
			drawCheckPreview(c, x+4, y+2, w-5, bg, pr)
		}
		return
	}
	c.Text(x+4, y+1, w-5, meta, style(muted, bg, false))
	if stride == 3 {
		space := w - 5
		if a.zoomList() && w >= 76 && pr.HasDiffStats {
			plus, minus := fmt.Sprintf("+%d", pr.Added), fmt.Sprintf("−%d", pr.Deleted)
			_, files := a.changedFileLabels(pr.ChangedFiles)
			span := screen.TextWidth(files+plus+minus) + 4
			if span+24 < space {
				space -= span + 3
				start := x + w - 1 - span
				c.Text(start, y+2, span, files, style(muted, bg, false))
				start += screen.TextWidth(files) + 2
				c.Text(start, y+2, len(plus), plus, style(green, bg, true))
				c.Text(start+len(plus)+2, y+2, screen.TextWidth(minus), minus, style(red, bg, true))
			}
		}
		drawCheckPreview(c, x+4, y+2, space, bg, pr)
	}
	if (a.dashboard() || a.zoomList()) && len(pr.Checks) > 0 {
		a.drawCheckCounts(c, x+w-1, y+1, w-7-screen.TextWidth(meta), bg, pr.Checks)
	}
}

// Keep the whole breakdown together. When space is tight the PR state
// marker is still visible, and the author's name keeps its full width.
func (a *app) drawCheckCounts(c *screen.Canvas, end, y, available, bg int, checks []review.Check) {
	var counts checkCounts
	counts.add(checks)
	rows := a.countRows(counts)
	width := -1
	for _, r := range rows {
		if r.n > 0 {
			width += 2 + len(fmt.Sprint(r.n))
		}
	}
	if width > available {
		return
	}
	x := end - width
	for _, r := range rows {
		if r.n == 0 {
			continue
		}
		value := fmt.Sprint(r.n)
		c.Text(x, y, 1+len(value), r.mark+value, style(r.fg, bg, true))
		x += 2 + len(value)
	}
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
	label := "PR CI"
	totalWidth := len(label)
	if barWidth > 0 {
		totalWidth += barWidth + 2
	}
	for _, state := range states {
		text := fmt.Sprintf("%s %d", stateMark(state), counts[state])
		segments = append(segments, text)
		totalWidth += 2 + screen.TextWidth(text)
	}
	if width-2-totalWidth < headingWidth+4 {
		totalWidth -= len(label) - 2
		label = "CI"
	}
	// Keep all three counts visible when even the short label is tight.
	if width-2-totalWidth < headingWidth+4 {
		for i, segment := range segments {
			segments[i] = strings.Replace(segment, " ", "", 1)
		}
		totalWidth -= len(segments)
	}
	x := width - 2 - totalWidth
	if x < headingWidth+4 {
		return
	}
	c.Text(x, 1, len(label), label, style(muted, chrome, true))
	x += len(label)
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

func (a *app) allPassing() bool {
	if a.query != "" || a.View.Filter != review.Failing || len(a.prs) == 0 || a.lastRefresh.IsZero() || a.refreshFailed || a.loading {
		return false
	}
	return !slices.ContainsFunc(a.prs, func(pr review.PR) bool { return pr.State() != review.Passing })
}
