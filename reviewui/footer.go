package reviewui

import (
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) drawFooter(c *screen.Canvas) {
	w, h := c.Size()
	y := h - 2
	if a.prompt != noPrompt && a.prompt != commandPrompt {
		a.drawPrompt(c, y, w)
		return
	}
	if !a.dashboard() {
		horizontal(c, 0, y, w, rule, base)
	}
	status := a.footerStatus(w)
	if a.runs.open {
		if status != "" {
			c.Text(2, y, w-4, status, style(link, base, false))
		}
		a.drawActionsContext(c)
		return
	}
	if w >= splitAt && h >= 15 && screen.TextWidth(status) <= w-20 {
		a.drawStatusRows(c, status, a.footerHints(w))
		return
	}
	if status != "" {
		c.Fill(2, y, w-4, 1, style(ink, base, false))
		c.Text(2, y, w-4, status, style(link, base, false))
	}
	a.drawStatusLine(c, a.footerHints(w))
}

func (a *app) drawPrompt(c *screen.Canvas, y, w int) {
	c.Fill(0, y, w, 2, style(ink, chrome, false))
	caption := a.tr("PRを検索  #番号・タイトル・作成者", "Find PRs  #number, title, author")
	if a.prompt == logSearchPrompt {
		caption = a.tr("ログ内検索  Enter 検索", "Find in log  Enter Find")
	}
	x := a.drawMode(c, y, w-4-screen.TextWidth(caption))
	c.Text(x, y, w-x-2, caption, style(link, chrome, true))
	c.Text(2, y+1, 2, "/", style(link, chrome, true))
	c.Text(4, y+1, w-5, a.promptDisplay(w-5), style(ink, chrome, false))
}

func (a *app) footerStatus(w int) string {
	status := a.label(a.status)
	if status == "" {
		status = a.deliveryNotice()
	}
	switch {
	case a.jobLog != nil && a.jobLog.repository && a.prefix == 'g':
		status = a.label(hint(shortcut(term.Home), "先頭", "top"))
	case a.jobLog != nil && a.jobLog.repository && a.prefix == ' ':
		status = a.label(hint(shortcut(toggleLanguage), "言語", "language"))
	case a.prefix == 'g':
		status = a.joinHints("   ",
			hint(shortcut(term.Home), "先頭", "top"),
			hint(shortcut(nextPageTab), "次のタブ", "next tab"), hint(shortcut(previousPageTab), "前のタブ", "previous tab"),
			hint(shortcut(toggleGraph), "フロー", "graph"), hint(shortcut(toggleReplay), "再生", "replay"), historyHint,
		)
	case a.prefix == ' ':
		suffix := func(action rune, ja, en string) message { return hint(keyName(keymap.byAction[action].key), ja, en) }
		booth := suffix(toggleBooth, "実況", "booth")
		send, lang := suffix(sendCI, "CI共有", "send CI"), suffix(toggleLanguage, "言語", "language")
		if a.Agent != "" {
			status = "Space + " + a.joinHints("   ", send, booth, lang)
		} else {
			status = "Space + " + a.joinHints("   ", booth, send, lang)
		}
	case a.prefix == 23:
		status = a.tr("Ctrl+W + h 一覧   l 詳細   w 切替", "Ctrl+W + h list   l details   w switch")
	case a.poll.limited(time.Now()):
		status = a.limitNotice(w, time.Now())
	case !a.retry.due.IsZero():
		wait := countdown(time.Until(a.retry.due))
		status = a.tr("再試行まで ", "Retry in ") + wait + a.tr(" · r 今すぐ", " · r now")
	case a.loading:
		status = a.refreshStatus(w)
	case a.prReplaced && a.jobLog != nil && !a.jobLog.repository:
		status = a.tr("PR変更 · Escで一覧", "PR changed · Esc")
	case a.prReplaced && a.jobLog == nil && a.selected != 0 && !a.titleOpen:
		hint := a.tr("PR変更 · Enterで選択", "PR changed · Enter")
		if w < 24 {
			hint = a.tr("PR変更 · Enter", "PR changed · Enter")
		}
		if status != "" && screen.TextWidth(hint+" · "+status) <= w-4 {
			hint += " · " + status
		}
		status = hint
	case a.jobLog == nil && a.detailFocus && a.tab == checksTab && a.runReplaced:
		status = a.tr("元の実行が一覧にありません · 4 または [ ] で選択", "Previous run unavailable · select with 4 or [ ]")
	case a.jobLog == nil && a.query != "" && status == "":
		status = a.tr("全CI状態を検索中  :noh 解除", "Searching all CI states  :noh clear")
	}
	if status == "" {
		status = a.refreshStatus(w)
	}
	return status
}

// Keep display keys and click targets in sync. These labels are built once,
// while the choice of locale and layout remains specific to each frame.
func hint(keys, ja, en string) message {
	return message{keys + " " + ja, keys + " " + en}
}

var (
	tabKeys          = shortcut(nextPageTab) + "/" + shortcut(previousPageTab)
	endKeys          = shortcut(term.Home) + "/" + shortcut(term.End)
	moveHint         = hint("hjkl", "移動", "Move")
	scrollHint       = hint("jk", "移動", "Scroll")
	tabHint          = hint(tabKeys, "タブ", "Tabs")
	endHint          = hint(endKeys, "先頭末尾", "Ends")
	findHint         = hint(shortcut('/'), "検索", "Find")
	shortTitleHint   = hint(shortcut('K'), "題", "Title")
	titleHint        = hint(shortcut('K'), "タイトル", "Title")
	listHint         = hint(shortcut('h'), "一覧", "List")
	runsHint         = hint("[ ]", "実行", "Runs")
	jobsHint         = hint("{}", "ジョブ", "Jobs")
	graphHint        = hint(shortcut(toggleGraph), "図", "Graph")
	boothHint        = hint(shortcut(toggleBooth), "実況", "Booth")
	historyHint      = hint(shortcut(toggleHistory), "履歴", "History")
	replayHint       = hint(shortcut(toggleReplay), "再生", "Replay")
	shareHint        = hint(shortcut(sendCI), "共有", "Send")
	backToChecksHint = hint(shortcut(27), "結果", "Checks")
)

func (a *app) sendHint() string { return a.label(shareHint) }

func (a *app) hints(labels ...message) string { return a.joinHints("  ", labels...) }

func (a *app) joinHints(separator string, labels ...message) string {
	var line strings.Builder
	line.Grow(16 * len(labels))
	for i, label := range labels {
		if i > 0 {
			line.WriteString(separator)
		}
		line.WriteString(a.label(label))
	}
	return line.String()
}

func (a *app) footerHints(w int) string {
	switch {
	case a.jobLog != nil:
		return a.jobLogHints(w)
	case a.titleOpen:
		if w < 42 {
			return "jk  Esc / K"
		}
		return a.tr("jk 移動  Esc または K で閉じる", "jk Scroll  Esc or K Close")
	case !a.detailFocus:
		return a.listHints(w)
	}
	keys := a.detailHints(w)
	appendIfFits := func(hint string) {
		if screen.TextWidth(keys+"  "+hint) <= w-4 {
			keys += "  " + hint
		}
	}
	if a.tab == checksTab && a.checkView != replayPane {
		if a.checkView != historyPane {
			appendIfFits(a.label(historyHint))
		}
		appendIfFits(a.label(replayHint))
		if a.Agent != "" {
			appendIfFits(a.sendHint())
		}
	}
	if w >= 50 {
		appendIfFits(a.label(titleHint))
	}
	return keys
}

func (a *app) listHints(w int) string {
	if a.View.Source == "github" {
		if w < 28 {
			return "hjkl / K :runs"
		}
		if w < 42 {
			return "hjkl / K gt/gT :runs"
		}
		if w < splitAt {
			return "hjkl  /  K  gt/gT  :runs"
		}
		return a.hints(moveHint, findHint, shortTitleHint, hint(":runs", "Actions", "Actions"), tabHint, graphHint, historyHint)
	}
	switch {
	case w < 28:
		return "hjkl / " + tabKeys + " K"
	case w < 42:
		return "hjkl / " + tabKeys + " " + a.label(shortTitleHint)
	case w < splitAt:
		return a.hints(moveHint, tabHint, findHint, shortTitleHint)
	default:
		return a.hints(moveHint, endHint, findHint, shortTitleHint, tabHint, graphHint, historyHint)
	}
}

func (a *app) detailHints(w int) string {
	switch a.tab {
	case checksTab:
		switch a.checkView {
		case historyPane:
			other := hint(shortcut(toggleRadar), "レーダー", "Radar")
			if a.radar {
				other = historyHint
			}
			keys := a.hints(scrollHint, runsHint, other, hint("r", "再取得", "Refresh"), backToChecksHint)
			if screen.TextWidth(keys) > w-4 {
				next := shortcut(toggleRadar)
				if a.radar {
					next = shortcut(toggleHistory)
				}
				return "jk gg/G [ ] " + next + " r Esc"
			}
			return keys
		case replayPane:
			keys := a.hints(
				hint(shortcut(' '), "再生/停止", "Play/Pause"), hint("h/l", "前後", "Seek"), scrollHint,
				hint(endKeys, "先頭/末尾", "Ends"), runsHint, hint(shortcut(27), "戻る", "Back"),
			)
			if screen.TextWidth(keys) <= w-4 {
				return keys
			}
			if w < 29 {
				return "Space h/l jk Esc"
			}
			return "Space h/l jk " + endKeys + " [ ] Esc"
		case boothPane:
			if w < 42 {
				return "jk [ ] Esc h K"
			}
			return a.hints(hint("jk", "実況全文", "Read all"), runsHint, backToChecksHint, listHint)
		default:
			return a.checkKeyHints(w, a.checkView == graphPane)
		}
	case filesTab:
		if w < 42 {
			return "jk [ ] " + tabKeys + " h K"
		}
		return a.hints(scrollHint, hint("[ ]", "ファイル", "Files"), tabHint, listHint)
	default:
		if w < 42 {
			return "jk " + tabKeys + " " + a.label(listHint) + " " + a.label(shortTitleHint)
		}
		return a.hints(scrollHint, tabHint, listHint, graphHint)
	}
}

func (a *app) checkKeyHints(width int, graph bool) string {
	if !a.hasCheckJobs() {
		if graph {
			if width < 50 {
				return "jk [ ] " + shortcut(toggleBooth) + " Esc h K"
			}
			return a.hints(scrollHint, runsHint, boothHint, backToChecksHint, listHint)
		}
		if width < 50 {
			return "jk [ ] " + shortcut(toggleGraph) + " " + shortcut(toggleBooth) + " h K"
		}
		return a.hints(graphHint, boothHint, listHint, runsHint)
	}
	var navigation string
	switch {
	case width < 57 && graph:
		navigation = "{} [ ] Esc jk"
	case width < 57:
		navigation = "{} [ ] " + shortcut(toggleGraph) + " h"
	case graph:
		navigation = a.hints(jobsHint, runsHint, backToChecksHint, scrollHint, boothHint)
	default:
		navigation = a.hints(jobsHint, runsHint, graphHint, listHint, boothHint)
	}
	if a.checkChoiceLost() {
		return navigation
	}
	return a.label(openLogHint) + "  " + navigation
}

func (a *app) drawKeyHints(c *screen.Canvas, x, y, width int, hints string, bg int) {
	for _, segment := range strings.Split(hints, "  ") {
		if width <= 0 {
			return
		}
		segmentWidth := screen.TextWidth(segment)
		a.mouse.footerTargets(x, y, min(width, segmentWidth), segment)
		if segmentWidth > width {
			c.Text(x, y, width, segment, style(muted, bg, false))
			return
		}
		key, _, _ := strings.Cut(segment, " ")
		c.Text(x, y, segmentWidth, segment, style(muted, bg, false))
		c.Text(x, y, screen.TextWidth(key), key, style(ink, bg, true))
		x += segmentWidth + 2
		width -= segmentWidth + 2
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
