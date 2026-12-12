package reviewui

import (
	"strings"

	"github.com/anton-fuji/ghatop/screen"
)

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
		caption := editor + "  " + action
		x := a.drawMode(c, y, w-4-screen.TextWidth(caption))
		c.Text(x, y, w-x-2, caption, style(link, chrome, true))
		c.Text(2, y+1, 2, mark, style(link, chrome, true))
		c.Text(4, y+1, w-5, a.promptDisplay(w-5), style(ink, chrome, false))
		return
	}
	if !a.dashboard() {
		horizontal(c, 0, y, w, rule, base)
	}
	status := a.status.text(a.View.Locale)
	if status == "" {
		status = a.deliveryNotice()
	}
	switch {
	case a.prefix == 'g':
		status = a.tr("gg 先頭   gt 次のタブ   gT 前のタブ   gw フロー   gr 再生", "gg top   gt next tab   gT previous tab   gw graph   gr replay")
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
		status = a.refreshStatus(w)
	case a.jobLog == nil && a.tab == checksTab && a.runReplaced:
		status = a.tr("元の実行が一覧にありません · 4 または [ ] で選択", "Previous run unavailable · select with 4 or [ ]")
	case a.jobLog == nil && a.query != "" && status == "":
		status = a.tr("全CI状態を検索中  :noh 解除", "Searching all CI states  :noh clear")
	}
	if status == "" {
		status = a.refreshStatus(w)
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
		case a.tab == checksTab && a.checkView == replayPane:
			keys = a.tr("Space 再生/停止  h/l 前後  jk 移動  gg/G 先頭/末尾  [ ] 実行  Esc 戻る", "Space Play/Pause  h/l Seek  jk Scroll  gg/G Ends  [ ] Runs  Esc Back")
			if screen.TextWidth(keys) > w-4 {
				keys = "Space h/l jk gg/G [ ] Esc"
				if w < 29 {
					keys = "Space h/l jk Esc"
				}
			}
		case a.tab == checksTab && a.checkView == summaryPane:
			keys = a.tr("gw 図  Space+b 実況  h 一覧  [ ] 実行", "gw Graph  Space+b Booth  h List  [ ] Runs")
			if w < 50 {
				keys = "jk [ ] gw Space+b h K"
			}
			if a.hasCheckJobs() {
				keys = a.checkKeyHints(w, false)
			}
		case a.tab == checksTab && a.checkView == graphPane:
			keys = a.tr("jk 移動  [ ] 実行  Space+b 実況  Esc 結果  h 一覧", "jk Scroll  [ ] Runs  Space+b Booth  Esc Checks  h List")
			if w < 50 {
				keys = "jk [ ] Space+b Esc h K"
			}
			if a.hasCheckJobs() {
				keys = a.checkKeyHints(w, true)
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
	if a.detailFocus && a.jobLog == nil && !a.titleOpen && a.tab == checksTab && a.checkView != replayPane {
		replay := a.tr("gr 再生", "gr Replay")
		if screen.TextWidth(keys+"  "+replay) <= w-4 {
			keys += "  " + replay
		}
	}
	if a.jobLog == nil && a.Agent != "" && a.detailFocus && !a.titleOpen && a.tab == checksTab && a.checkView != replayPane {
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
	a.drawStatusLine(c, keys)
}

func (a *app) checkKeyHints(width int, graph bool) string {
	action := a.tr("Enter ログ", "Enter Log")
	if a.checkChoiceLost() {
		action = ""
	}
	navigation := a.tr("{} ジョブ  [ ] 実行  gw 図  h 一覧  Space+b 実況", "{} Jobs  [ ] Runs  gw Graph  h List  Space+b Booth")
	if graph {
		navigation = a.tr("{} ジョブ  [ ] 実行  Esc 結果  jk 移動  Space+b 実況", "{} Jobs  [ ] Runs  Esc Checks  jk Scroll  Space+b Booth")
	}
	if width < 57 {
		navigation = "{} [ ] gw h"
		if graph {
			navigation = "{} [ ] Esc jk"
		}
	}
	if action == "" {
		return navigation
	}
	return action + "  " + navigation
}

func (a *app) drawKeyHints(c *screen.Canvas, x, y, width int, hints string) {
	for _, segment := range strings.Split(hints, "  ") {
		if width <= 0 {
			return
		}
		segmentWidth := screen.TextWidth(segment)
		a.mouse.footerTargets(x, y, min(width, segmentWidth), segment)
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
