package reviewui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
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
)

func style(fg, bg int, bold bool) screen.Style { return screen.Style{FG: fg, BG: bg, Bold: bold} }

type detailLine struct {
	text     string
	fg       int
	bold     bool
	mark     review.Filter
	outcome  string
	job      bool
	selected bool
}

func (a *app) bodyHeight() int { return max(0, a.height-bodyTop-2) }

func (a *app) detailPageSize() int {
	headerHeight := 4
	if pr, ok := a.selectedPR(); ok {
		headerHeight = a.prHeaderHeight(len(a.prTitleRows(pr, a.width-8)))
	}
	switch a.tab {
	case filesTab:
		headerHeight += 2
	case checksTab:
		headerHeight++
		if a.checkView == graphPane {
			headerHeight++
		}
	}
	return max(1, a.height-4-headerHeight)
}

func (a *app) listRowHeight() int {
	if a.bodyHeight() < 7 {
		return 1
	}
	return 2
}

func (a *app) listPage() int { return max(1, (a.bodyHeight()-2)/a.listRowHeight()) }

func (a *app) frame() *screen.Canvas {
	w, h := a.width, a.height
	canvas := screen.New(w, h, nil)
	canvas.Fill(0, 0, w, h, style(ink, base, false))
	if w < 22 || h < 9 {
		canvas.Text(0, 0, w, a.tr("端末を広げてください", "Enlarge the terminal"), style(yellow, base, true))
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
		a.drawDetail(canvas, 2, detailTop, w-4, h-detailTop-2, prs)
	} else if w >= splitAt {
		left := min(58, w*45/100)
		a.drawList(canvas, 2, bodyTop, left-3, body, prs)
		for row := bodyTop; row < bodyTop+body; row++ {
			canvas.Text(left-1, row, 1, "│", style(rule, base, false))
		}
		a.drawDetail(canvas, left+1, bodyTop, w-left-3, body, prs)
	} else {
		a.drawList(canvas, 2, bodyTop, w-4, body, prs)
	}

	a.drawFooter(canvas)
	if a.helpOpen {
		a.drawHelp(canvas)
	} else if a.prompt == commandPrompt {
		a.drawCommandPalette(canvas)
	}
	return canvas
}

func (a *app) drawHeader(c *screen.Canvas, count int) {
	w, _ := c.Size()
	c.Fill(0, 0, w, 1, style(ink, chrome, false))
	source := a.sourceLabel()
	repoWidth := w - 4
	if a.prompt == noPrompt || a.prompt == commandPrompt {
		hint := a.tr(": コマンド  ? ヘルプ", ": Commands  ? Help")
		if screen.TextWidth(source)+screen.TextWidth(hint)+2 > repoWidth {
			hint = ":  ?"
		}
		hintWidth := screen.TextWidth(hint)
		repoWidth -= hintWidth + 2
		c.Text(w-hintWidth-2, 0, hintWidth, hint, style(link, chrome, true))
	}
	const brand = "ghatop"
	if context, ok := strings.CutPrefix(source, brand); ok {
		c.Text(1, 0, len(brand)+2, " "+brand+" ", style(link, active, true))
		c.Text(2+len(brand)+1, 0, repoWidth-len(brand)-1, context, style(muted, chrome, false))
	} else {
		c.Text(2, 0, repoWidth, source, style(ink, chrome, true))
	}
	if a.detailFocus || a.titleOpen {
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
	c.Text(2, 1, w-4, heading, style(ink, chrome, true))
	a.drawCICounts(c, w, screen.TextWidth(heading))
	horizontal(c, 0, 2, w, rule, base)
	horizontal(c, 2, 2, min(w-4, screen.TextWidth(label)), link, base)
}

func (a *app) drawFooter(c *screen.Canvas) {
	w, h := c.Size()
	y := h - 2
	if a.prompt != noPrompt && a.prompt != commandPrompt {
		c.Fill(0, y, w, 2, style(ink, chrome, false))
		editor := a.tr("ローカル編集", "Local editor")
		mark := "›"
		action := a.tr("Enter 適用 · Esc 閉じる", "Enter apply · Esc close")
		switch a.prompt {
		case searchPrompt:
			editor, mark = a.tr("PRを検索", "Find PRs"), "/"
			action = a.tr("#番号・タイトル・作成者", "#number, title, author")
		case logSearchPrompt:
			editor, mark = a.tr("ログ内検索", "Find in log"), "/"
			action = a.tr("Enter 検索", "Enter Find")
		case editPrompt:
			if a.AI == "codex" {
				editor = "Codex"
			}
		}
		c.Text(2, y, w-4, editor+"  "+action, style(link, chrome, true))
		c.Text(2, y+1, 2, mark, style(link, chrome, true))
		c.Text(4, y+1, w-5, a.promptDisplay(w-5), style(ink, chrome, false))
		return
	}
	horizontal(c, 0, y, w, rule, base)
	status := a.status.text(a.View.Locale)
	if status == "" {
		status = a.ciStatus.text(a.View.Locale)
	}
	switch {
	case a.prefix == 'g':
		status = a.tr("gg 先頭   gt 次のタブ   gT 前のタブ   gw フロー", "gg top   gt next tab   gT previous tab   gw graph")
	case a.prefix == ' ':
		status = a.tr("Space + a 編集   b 実況   c CI共有   l 言語   w 保存", "Space + a edit   b booth   c send CI   l language   w save")
		if a.Agent != "" {
			status = a.tr("Space + c CI共有   a 編集   b 実況   l 言語", "Space + c send CI   a edit   b booth   l language")
		}
	case a.prefix == 23:
		status = a.tr("Ctrl+W + h 一覧   l 詳細   w 切替", "Ctrl+W + h list   l details   w switch")
	case a.editing:
		status = a.tr("画面を編集中 · 一覧は操作できます", "Editing view · navigation is available")
	case a.loading:
		status = a.tr("PRを読み込み中", "Loading pull requests")
	case a.jobLog == nil && a.tab == checksTab && a.runReplaced:
		status = a.tr("元の実行が一覧にありません · 4 または [ ] で選択", "Previous run unavailable · select with 4 or [ ]")
	case a.jobLog == nil && a.query != "" && status == "":
		status = a.tr("全CI状態を検索中  :noh 解除", "Searching all CI states  :noh clear")
	}
	if status != "" {
		c.Fill(2, y, w-4, 1, style(ink, base, false))
		c.Text(2, y, w-4, status, style(link, base, false))
	}
	keys := a.tr("hjkl 移動  gg/G 先頭末尾  / 検索  K 題  gt/gT タブ  Space+a 編集  :w 保存",
		"hjkl Move  gg/G Ends  / Find  K Title  gt/gT Tabs  Space+a Edit  :w Save")
	if w < splitAt {
		keys = a.tr("hjkl 移動  gt/gT タブ  / 検索  K 題", "hjkl Move  gt/gT Tabs  / Find  K Title")
	}
	if w < 42 {
		keys = "hjkl / gt/gT K"
		if w >= 28 {
			keys = a.tr("hjkl / gt/gT K 題", "hjkl / gt/gT K Title")
		}
	}
	if a.jobLog != nil {
		keys = a.jobLogHints(w)
	} else if a.detailFocus || a.titleOpen {
		switch {
		case a.titleOpen:
			keys = a.tr("jk 移動  Esc または K で閉じる", "jk Scroll  Esc or K Close")
			if w < 42 {
				keys = "jk  Esc / K"
			}
		case a.tab == checksTab && a.checkView == summaryPane:
			keys = a.tr("gw 図  Space+b 実況  h 一覧  [ ] 実行", "gw Graph  Space+b Booth  h List  [ ] Runs")
			if w < 50 {
				keys = "jk [ ] gw Space+b h K"
			}
			if a.hasCheckJobs() {
				keys = a.tr("↵ ログ  {} 失敗ジョブ  [ ] 実行  gw 図  Space+b 実況  h 一覧", "↵ Log  {} Failed jobs  [ ] Runs  gw Graph  Space+b Booth  h List")
				if w < 57 {
					keys = a.tr("↵ ログ  {}  [ ]  gw  jk", "↵ Log  {}  [ ]  gw  jk")
				}
			}
		case a.tab == checksTab && a.checkView == graphPane:
			keys = a.tr("jk 移動  [ ] 実行  Space+b 実況  Esc 結果  h 一覧", "jk Scroll  [ ] Runs  Space+b Booth  Esc Checks  h List")
			if w < 50 {
				keys = "jk [ ] Space+b Esc h K"
			}
			if a.hasCheckJobs() {
				keys = a.tr("↵ ログ  {} 失敗ジョブ  [ ] 実行  jk 移動  Esc 結果", "↵ Log  {} Failed jobs  [ ] Runs  jk Scroll  Esc Checks")
				if w < 57 {
					keys = a.tr("↵ ログ  {}  [ ]  jk  Esc", "↵ Log  {}  [ ]  jk  Esc")
				}
			}
		case a.tab == checksTab && a.checkView == boothPane:
			keys = a.tr("jk 実況全文  [ ] 実行  Esc 結果  h 一覧", "jk Read all  [ ] Runs  Esc Checks  h List")
			if w < 42 {
				keys = "jk [ ] Esc h K"
			}
		case a.tab == filesTab:
			keys = a.tr("jk 移動  [ ] ファイル  gt/gT タブ  h 一覧", "jk Scroll  [ ] Files  gt/gT Tabs  h List")
			if w < 42 {
				keys = "jk [ ] gt/gT h K"
			}
		default:
			keys = a.tr("jk 移動  gt/gT タブ  h 一覧  Space+a 編集", "jk Scroll  gt/gT Tabs  h List  Space+a Edit")
			if w < 42 {
				keys = a.tr("jk gt/gT h 一覧 K 題", "jk gt/gT h List K Title")
			}
		}
	}
	if a.jobLog == nil && a.Agent != "" && a.detailFocus && !a.titleOpen && a.tab == checksTab {
		share := a.tr("Space+c 共有", "Space+c Send")
		if screen.TextWidth(keys+"  "+share) <= w-4 {
			keys += "  " + share
		}
	}
	if a.jobLog == nil && a.detailFocus && !a.titleOpen && w >= 50 {
		titleHelp := a.tr("K タイトル", "K Title")
		if screen.TextWidth(keys+"  "+titleHelp) <= w-4 {
			keys += "  " + titleHelp
		}
	}
	c.Fill(0, y+1, w, 1, style(muted, chrome, false))
	drawKeyHints(c, 2, y+1, w-4, keys)
}

func drawKeyHints(c *screen.Canvas, x, y, width int, hints string) {
	for _, segment := range strings.Split(hints, "  ") {
		if width <= 0 {
			return
		}
		segmentWidth := screen.TextWidth(segment)
		if segmentWidth > width {
			c.Text(x, y, width, segment, style(muted, chrome, false))
			return
		}
		key, _, _ := strings.Cut(segment, " ")
		c.Text(x, y, segmentWidth, segment, style(muted, chrome, false))
		c.Text(x, y, screen.TextWidth(key), key, style(ink, chrome, true))
		x += segmentWidth + 2
		width -= segmentWidth + 2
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

func horizontal(c *screen.Canvas, x, y, w, fg, bg int) {
	if w > 0 {
		c.Text(x, y, w, strings.Repeat("─", w), style(fg, bg, false))
	}
}

func (a *app) promptDisplay(width int) string {
	// Leave room for the visible insertion marker even when editing a long prompt.
	start, used := a.cursor, 1
	for start > 0 {
		next := screen.DefaultWidth(string(a.input[start-1]))
		if used+next > width {
			break
		}
		start--
		used += next
	}
	suffix, used := a.cursor, used
	for suffix < len(a.input) {
		next := screen.DefaultWidth(string(a.input[suffix]))
		if used+next > width {
			break
		}
		suffix++
		used += next
	}
	return string(a.input[start:a.cursor]) + "│" + string(a.input[a.cursor:suffix])
}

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

func (a *app) drawDetail(c *screen.Canvas, x, y, w, height int, prs []review.PR) {
	index := slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == a.selected })
	if index < 0 {
		a.pane(c, x, y, w, a.tr("PR詳細", "PR details"), a.detailFocus)
		return
	}
	pr := prs[index]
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
			c.Text(x+4, row, w-6, line.text, style(line.fg, bg, line.bold || line.selected))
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

func (a *app) checkSummary(checks []review.Check) string {
	counts := map[review.Filter]int{}
	skipped := 0
	for _, check := range checks {
		if strings.EqualFold(check.Outcome, "skipped") {
			skipped++
		} else {
			counts[check.State]++
		}
	}
	var summary []string
	for _, state := range []review.Filter{review.Failing, review.Pending, review.Passing} {
		if count := counts[state]; count > 0 {
			summary = append(summary, fmt.Sprintf("%d %s", count, stateLabel(a, state)))
		}
	}
	if skipped > 0 {
		summary = append(summary, fmt.Sprintf(a.tr("%d スキップ", "%d skipped"), skipped))
	}
	if unknown := counts[""]; unknown > 0 {
		summary = append(summary, fmt.Sprintf(a.tr("%d 不明", "%d unknown"), unknown))
	}
	return strings.Join(summary, "  /  ")
}

func stateColor(state review.Filter) int {
	switch state {
	case review.Failing:
		return red
	case review.Passing:
		return green
	default:
		return yellow
	}
}

func stateMark(state review.Filter) string {
	switch state {
	case review.Failing:
		return "×"
	case review.Passing:
		return "✓"
	default:
		return "○"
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
