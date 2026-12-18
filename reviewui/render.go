package reviewui

import (
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/screen"
)

// ANSI 256 palette, plus one because zero denotes the terminal default.
const (
	ink    = 254
	muted  = 247
	link   = 75
	green  = 78
	red    = 204
	yellow = 221
	base   = 233
	chrome = 235
	rule   = 239
	wire   = 245
	active = 237

	bodyTop = 4
	splitAt = 84
)

const (
	selectionBG = 257 + iota
	tabBG
	tabFG
	tabKeyFG
	popupBG
	additionFG
	deletionFG
	branchFG
	runSelectionBG
	selectionFG
	selectionMarker
	selectionBranch
	keyHintFG
	diffAddedBG
	diffRemovedBG
	diffAddedText
	diffRemovedText
	diffHunkFG
	diffHunkBG
	diffLineNumber
	diffSeparator
	diffContextFG
	logAddedBG
	logRemovedBG
	logHunkBG
	logAddedText
	logRemovedText
)

func style(fg, bg int, bold bool) screen.Style { return screen.Style{FG: fg, BG: bg, Bold: bold} }

func (a *app) bodyHeight() int {
	if a.zoomList() {
		return a.height - 4
	}
	return max(0, a.height-bodyTop-2)
}

func (a *app) detailPageSize() int {
	headerHeight := 4
	if pr, ok := a.selectedPR(); ok {
		headerHeight = a.prHeaderHeight(len(a.prTitleRows(pr, a.width-8)))
	}
	if a.zoom.active {
		headerHeight = 0
	}
	switch a.tab {
	case filesTab:
		headerHeight += 2
	case checksTab:
		headerHeight++
		if a.checkView == replayPane {
			return max(1, replayPageRows(a.width-4, a.height-4-headerHeight))
		}
		if a.checkView == graphPane {
			headerHeight++
		}
	}
	return max(1, a.height-4-headerHeight)
}

func (a *app) listRowHeight(count int) int {
	if a.bodyHeight() < 7 {
		return 1
	}
	// Expand short lists only when every visible PR still fits.
	if (a.dashboard() || a.zoomList()) && count > 0 {
		available := (a.bodyHeight() - 2) / count
		if available >= 3 {
			return min(4, available)
		}
	}
	return 2
}

func (a *app) listLayout(count int) (page, stride int) {
	stride = a.listRowHeight(count)
	return max(1, (a.bodyHeight()-2)/stride), stride
}

func (a *app) branchInBorder() bool {
	return a.width >= splitAt && a.height >= 15 && !a.dashboard() && !a.zoomList() && (a.prompt == noPrompt || a.prompt == commandPrompt)
}

func (a *app) frame() *screen.Canvas {
	w, h := a.width, a.height
	now := time.Now()
	a.motion.begin(now)
	for id, until := range a.changedChecks {
		if !now.Before(until) {
			delete(a.changedChecks, id)
			delete(a.motion.previous, id)
		}
	}
	a.mouse.beginFrame()
	a.mouse.footer = a.scopeKeys().click
	a.replay.track = image.Rectangle{}
	canvas := a.canvas
	var cw, ch int
	if canvas != nil {
		cw, ch = canvas.Size()
	}
	if canvas == nil || cw != w || ch != h {
		canvas = screen.New(w, h, nil)
		a.canvas = canvas
	}
	canvas.Fill(0, 0, w, h, style(ink, base, false))
	if w < 22 || h < 9 {
		canvas.Text(0, 0, w, a.tr("端末を広げてください", "Enlarge the terminal"), style(yellow, base, true))
		return canvas
	}
	if a.prefix != 0 || a.count != 0 {
		defer a.drawPending(canvas)
	}
	if a.runs.open {
		a.drawHeader(canvas, 0)
		a.drawRuns(canvas)
		a.drawActionsContext(canvas)
		switch {
		case a.panel.kind != 0:
			a.drawActivity(canvas)
		case a.quota.open:
			a.drawQuota(canvas)
		case a.helpOpen:
			a.drawHelp(canvas)
		case a.prompt == commandPrompt:
			a.drawCommandPalette(canvas)
		}
		return canvas
	}
	prs := a.visible()
	a.drawHeader(canvas, len(prs))

	body := a.bodyHeight()
	if a.jobLog != nil {
		a.drawJobLog(canvas)
	} else if a.titleOpen {
		a.drawTitleSheet(canvas, 2, 2, w-4, h-4)
	} else if a.detailFocus {
		const detailTop = 2
		a.drawDetail(canvas, 2, detailTop, w-4, h-detailTop-2)
	} else if a.zoomList() {
		a.drawList(canvas, 2, 2, w-4, body, prs)
	} else if a.dashboard() {
		a.drawDashboard(canvas, prs)
	} else if w >= splitAt {
		left := a.mouse.split(w, min(58, w*45/100))
		a.drawList(canvas, 2, bodyTop, left-3, body, prs)
		for row := bodyTop; row < bodyTop+body; row++ {
			canvas.Text(left-1, row, 1, "│", style(rule, base, false))
		}
		a.drawDetail(canvas, left+1, bodyTop, w-left-3, body)
	} else {
		a.drawList(canvas, 2, bodyTop, w-4, body, prs)
	}

	a.drawFooter(canvas)
	if a.branchInBorder() {
		drawDetailBorder(canvas, w, h)
		if pr, ok := a.selectedPR(); !a.zoom.active && ok && pr.Head != "" && a.jobLog == nil {
			branch := pr.Head
			if pr.Base != "" {
				branch += " → " + pr.Base
			}
			paneCaption(canvas, 1, 1, w-2, branch, link)
		}
	}
	if a.zoom.active && !a.titleOpen {
		if !a.zoomList() {
			a.drawZoomCaption(canvas, w)
		}
		if a.zoom.top != nil && a.zoom.clamped < 0 {
			a.zoom.clamped = *a.zoom.top
		}
	}
	if a.panel.kind != 0 {
		a.drawActivity(canvas)
	} else if a.quota.open {
		a.drawQuota(canvas)
	} else if a.helpOpen {
		a.drawHelp(canvas)
	} else if a.prompt == commandPrompt {
		a.drawCommandPalette(canvas)
	}
	return canvas
}

func (a *app) headerHint() string {
	if a.prompt != noPrompt && a.prompt != commandPrompt {
		return ""
	}
	hint := a.tr(": コマンド  ? ヘルプ", ": Commands  ? Help")
	if screen.TextWidth(a.sourceLabel())+screen.TextWidth(hint)+6 > a.width-4 {
		return ":  ?"
	}
	return hint
}

func (a *app) drawHeader(c *screen.Canvas, count int) {
	w, _ := c.Size()
	c.Fill(0, 0, w, 1, style(ink, chrome, false))
	source := a.sourceLabel()
	repoWidth := w - 4
	if hint := a.headerHint(); hint != "" {
		hintWidth := screen.TextWidth(hint)
		repoWidth -= hintWidth + 2
		helpX := w - 2 - screen.TextWidth(hint[strings.Index(hint, "?"):])
		a.mouse.add(w-hintWidth-2, 0, helpX-(w-hintWidth-2), 1, mouseTarget{key: ':'})
		a.mouse.add(helpX, 0, w-2-helpX, 1, mouseTarget{key: '?'})
		c.Text(w-hintWidth-2, 0, hintWidth, hint, style(link, chrome, true))
	}
	start := 2
	if w >= splitAt {
		c.Text(start, 0, 2, "◈ ", style(link, chrome, true))
		start += 2
	}
	const brand = "ghatop"
	repoWidth = a.drawSync(c, start, repoWidth, source, time.Now())
	repoWidth = a.drawQuotaHint(c, start, repoWidth, source)
	a.headerEnd = repoWidth + 2
	space := repoWidth - start + 2
	if a.View.Source == "github" && screen.TextWidth(source) > space {
		_, name, _ := strings.Cut(a.View.Repo, "/")
		if len(brand)+1+screen.TextWidth(name) > space {
			c.Text(start, 0, space, screen.TailText(a.View.Repo, space), style(ink, chrome, true))
		} else {
			c.Text(start, 0, len(brand), brand, style(link, active, true))
			c.Text(start+len(brand)+1, 0, space-len(brand)-1, screen.TailText(a.View.Repo, space-len(brand)-1), style(ink, chrome, false))
		}
	} else {
		c.Text(start, 0, len(brand), brand, style(link, active, true))
		c.Text(start+len(brand), 0, space-len(brand), strings.TrimPrefix(source, brand), style(ink, chrome, false))
	}
	if a.runs.open {
		return
	}
	if w >= splitAt && a.height >= 15 && a.prompt == noPrompt && !a.helpOpen {
		a.drawHeaderContext(c, start+screen.TextWidth(source), a.headerEnd)
	}
	if a.detailFocus || a.titleOpen || a.jobLog != nil {
		horizontal(c, 0, 1, w, rule, base)
		return
	}
	c.Fill(0, 1, w, 2, style(ink, chrome, false))
	label := a.tr("プルリクエスト", "Pull requests")
	if w < 38 && len(a.prs) > 0 {
		label = "PR"
	}
	heading := fmt.Sprintf("%s  %d", label, count)
	if count != len(a.prs) {
		heading += fmt.Sprintf("/%d", len(a.prs))
	}
	if a.zoomList() && w < splitAt {
		restore := a.restoreLabel()
		x := w - screen.TextWidth(restore) - 2
		c.Text(2, 1, x-3, heading, style(ink, chrome, true))
		a.drawRestore(c, restore, x, chrome)
		return
	}
	c.Text(2, 1, w-4, heading, style(ink, chrome, true))
	a.drawCICounts(c, w, screen.TextWidth(heading))
	if a.dashboard() || a.zoomList() {
		return
	}
	horizontal(c, 0, 2, w, rule, base)
	horizontal(c, 2, 2, min(w-4, screen.TextWidth(label)), link, base)
}

func horizontal(c *screen.Canvas, x, y, w, fg, bg int) {
	if w > 0 {
		c.Text(x, y, w, strings.Repeat("─", w), style(fg, bg, false))
	}
}

func scrollIndicator(top, total, height int) string {
	above, below := top > 0, top+height < total
	switch {
	case above && below:
		return "↕"
	case above:
		return "↑"
	case below:
		return "↓"
	default:
		return ""
	}
}

// Optional context always yields to repository identity and sync warnings.
func (a *app) drawHeaderContext(c *screen.Canvas, x, end int) {
	x += 2
	if a.titleOpen || a.jobLog != nil || (a.detailFocus && !a.zoom.active) {
		return
	}
	pr, ok := a.selectedPR()
	if !ok || pr.Head == "" || end-x < 16 {
		return
	}
	branch := pr.Head
	if pr.Base != "" {
		branch += " → " + pr.Base
	}
	c.Text(x, 0, 1, "│", style(rule, chrome, false))
	c.Text(x+3, 0, end-x-5, branch, style(branchFG, chrome, false))
}
