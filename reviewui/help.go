package reviewui

import (
	"fmt"
	"image"
	"strings"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/screen"
)

type helpBinding struct {
	keys        string
	description message
}

type helpGroup struct {
	title    message
	bindings []helpBinding
}

func withCommand(action rune) string { return helpKey(action) + " · " + commandName(action) }

var syncHelp = helpGroup{message{"自動更新", "Auto refresh"}, []helpBinding{
	{helpKey(toggleSync), message{"自動更新を切り替え（再生中は除く）", "Toggle auto refresh outside replay"}},
	{":sync", message{"更新モードを確認", "Show refresh mode"}},
	{":sync auto", message{"利用状況に合わせて更新", "Use adaptive refresh"}},
	{":sync 10s", message{"更新間隔を指定（最短5秒）", "Set the interval (5s minimum)"}},
	{":sync off", message{"手動更新に切り替え", "Switch to manual refresh"}},
}}

var logHelpTitle = message{"ジョブログ", "Job log"}

var helpGroups = []helpGroup{
	{message{"移動", "Navigation"}, []helpBinding{
		{"j / k · ↓ / ↑", message{"下 / 上へ移動", "Move down / up"}},
		{"h / l", message{"一覧 / 詳細", "List / details"}},
		{helpKey(term.Home) + " / " + helpKey(term.End), message{"先頭 / 末尾へ", "Jump to the first / last row"}},
		{withCommand('z'), keymap.byAction['z'].description},
		{"Tab", message{"一覧⇄詳細", "Switch panes"}},
		{"Ctrl+U / Ctrl+D", message{"半画面上 / 下へ", "Scroll half a page up / down"}},
		{"Ctrl+B / Ctrl+F", message{"1画面上 / 下へ", "Scroll one page up / down"}},
	}},
	{message{"PRを探す・読む", "Find and read PRs"}, []helpBinding{
		{"/", message{"一覧でPR検索、会話・差分・チェックでは本文検索", "Find PRs in list or search conversation, diff or jobs"}},
		{"s", message{"PR番号・タイトル・作成者で検索", "Search PRs by number, title or author"}},
		{"n / N · " + commandName(clearSearch), message{"次 / 前の検索結果。:noh で解除", "Next / previous match. :noh clears the search"}},
		{helpKey('f') + " · " + helpKey('r'), message{"CIの絞り込み / 再取得", "Cycle the CI filter / refresh"}},
		{helpKey('1') + "–" + helpKey('4'), message{"概要・会話・差分・チェック", "Overview, Conversation, Files, Checks"}},
		{helpKey(nextPageTab) + " / " + helpKey(previousPageTab), message{"次 / 前のタブ", "Next / previous tab"}},
		{withCommand('o'), message{"PR・ジョブ・実行をGitHubで開く", "Open PR, job or run in browser"}},
		{withCommand('y'), message{"同じ対象のURLをコピー", "Copy PR, job or run URL"}},
		{helpKey('K'), message{"選択中のPRタイトルを全文表示", "Read the selected PR's full title"}},
	}},
	{message{"差分とCI", "Diffs and CI"}, []helpBinding{
		{"[ / ]", message{"前 / 次のファイルまたは実行", "Previous / next file or workflow run"}},
		{commandName(showRuns), keymap.byAction[showRuns].description},
		{withCommand(toggleHistory), keymap.byAction[toggleHistory].description},
		{withCommand(toggleRadar), keymap.byAction[toggleRadar].description},
		{withCommand(compareLogs), keymap.byAction[compareLogs].description},
		{withCommand(jumpFile), keymap.byAction[jumpFile].description},
		{withCommand(toggleReplay), message{"CIの実行を再生", "Open the CI timeline"}},
		{"Space · h / l", message{"再生・一時停止 / 前後に移動", "Play or pause / seek in replay"}},
		{withCommand(toggleGraph), message{"チェックの依存関係を図で見る", "Toggle the workflow dependency graph"}},
		{"{ / } · Enter", message{"失敗ジョブを選ぶ / ログを開く", "Select failed job / open log"}},
	}},
	{logHelpTitle, []helpBinding{
		{"j / k · gg / G", message{"ログを移動・先頭 / 末尾", "Scroll log · first / last"}},
		{withCommand('z'), keymap.byAction['z'].description},
		{"r", message{"ログを再取得", "Reload log"}},
		{"[e / ]e", message{"ログの前・次のエラーへ", "Previous / next error in log"}},
		{"/ · n / N", message{"ログを検索 / 次・前の一致", "Find in log / next or previous match"}},
		{withCommand(sendCI), message{"失敗を指定したエージェントに共有", "Send failures to the configured agent"}},
		{"h / Esc", message{"ログから戻る。図から結果へは Esc", "Back from log. Esc leaves graph"}},
	}},
	{message{"マウス", "Mouse"}, []helpBinding{
		{"Click", message{"PR・タブ・失敗ジョブを選択", "Select a PR, tab or failed job"}},
		{"Double-click", message{"PRの詳細・失敗ログを開く", "Open PR details or a failed job log"}},
		{"Wheel", message{"ポインター下をスクロール", "Scroll the pane under the pointer"}},
		{"Drag", message{"境界をドラッグして幅を調整", "Drag the divider to resize panes"}},
		{"Click outside", message{"ヘルプ・パレットを閉じる", "Dismiss help or the palette"}},
	}},
	syncHelp,
	{message{"画面設定", "View settings"}, []helpBinding{
		{": · Ctrl+P", message{"コマンドパレット", "Open the command palette"}},
		{commandName(showTimeline), keymap.byAction[showTimeline].description},
		{commandName(showContext), keymap.byAction[showContext].description},
		{commandName(showAPI), keymap.byAction[showAPI].description},
		{commandName(resetView), keymap.byAction[resetView].description},
		{withCommand('?'), message{"ヘルプを開く・閉じる。/ でキーを検索", "Toggle help. Use / to find shortcuts"}},
		{withCommand(toggleLanguage), message{"日本語 / 英語を切り替え", "Switch Japanese / English"}},
		{withCommand('q'), keymap.byAction['q'].description},
	}},
}

type helpRow struct {
	keys, text string
	section    bool
}

func (a *app) helpRows(width int) []helpRow {
	const keyColumn = 20
	var rows []helpRow
	query := strings.ToLower(strings.TrimSpace(string(a.helpSearch.query)))
	groups := a.keyboardHelp()
	for _, group := range groups {
		first := true
		// The PR guide covers both panes. Resolve each section against the
		// bindings used there, regardless of which pane opened help.
		keys := a.scopeKeys()
		if group.title == logHelpTitle {
			keys = a.bind.logs
		} else if !a.runs.open && a.jobLog != nil && !a.jobLog.repository {
			keys = a.bind.prs
		}
		for _, binding := range group.bindings {
			if a.bind.vim && binding.keys == "1–4" {
				tab := a.bind.prs.label("gt")
				binding.keys = "1" + tab + "–4" + tab
			}
			binding.keys = keys.help(binding.keys)
			if !binding.matches(query) {
				continue
			}
			if first {
				if len(rows) > 0 {
					rows = append(rows, helpRow{})
				}
				rows = append(rows, helpRow{text: group.title.text(a.View.Locale), section: true})
				first = false
			}
			room := width - keyColumn
			gutter := keyColumn
			if width < 50 {
				gutter = screen.TextWidth(binding.keys) + 2
				room = width - gutter
			}
			if room < 13 || screen.TextWidth(binding.keys) >= gutter {
				for _, keys := range screen.WrapWords(binding.keys, width) {
					rows = append(rows, helpRow{keys: keys})
				}
				for _, text := range screen.WrapWords(binding.description.text(a.View.Locale), width-2) {
					rows = append(rows, helpRow{text: "  " + text})
				}
				continue
			}
			for i, text := range screen.WrapWords(binding.description.text(a.View.Locale), room) {
				if i == 0 {
					pad := gutter - screen.TextWidth(binding.keys)
					rows = append(rows, helpRow{keys: binding.keys, text: strings.Repeat(" ", pad) + text})
				} else {
					rows = append(rows, helpRow{text: strings.Repeat(" ", gutter) + text})
				}
			}
		}
	}
	if len(rows) == 0 {
		return []helpRow{{text: a.tr("該当なし", "No matches")}}
	}
	return rows
}

func helpPageSize(height int) int {
	if height < 16 {
		return max(1, height-7)
	}
	return max(1, height-max(2, min(8, height/4))-3)
}

func popupWidth(w int) int {
	if w < 28 {
		return w - 2
	}
	if w < 56 {
		return w - 4
	}
	return min(76, w-12)
}

func (a *app) popupPosition(c *screen.Canvas, width, height int) (int, int) {
	w, h := c.Size()
	x, y := (w-width)/2, max(3, (h-height)/2)
	if a.runs.open {
		a.mouse.popup = image.Rect(x, y, x+width, y+height)
		return x, y
	}
	if a.dashboard() && y <= bodyTop-1 {
		if pr, ok := a.selectedPR(); ok {
			caption := fmt.Sprintf(" #%d  %s ", pr.Number, pr.Title)
			horizontal(c, 3, bodyTop-2, w-6, rule, base)
			c.Text(3, bodyTop-2, w-6, caption, style(link, base, true))
		}
	} else if (a.zoomList() || w < splitAt || h < 15) && y <= bodyTop+1 {
		a.drawPopupContext(c, y-1, w)
	}
	a.mouse.popup = image.Rect(x, y, x+width, y+height)
	return x, y
}

func (a *app) drawPopupContext(c *screen.Canvas, y, width int) {
	if a.jobLog != nil && a.jobLog.repository {
		return
	}
	if !a.detailFocus && !a.titleOpen {
		if pr, ok := a.selectedPR(); ok {
			c.Fill(0, y, width, 1, style(ink, base, false))
			c.Text(2, y, width-4, fmt.Sprintf("#%d  %s", pr.Number, pr.Title), style(link, base, true))
		}
	}
}

func drawPopupFrame(c *screen.Canvas, x, y, width, height int, title, scroll string) {
	c.Fill(x, y, width, height, style(ink, popupBG, false))
	border := style(rule, popupBG, false)
	edge := strings.Repeat("─", width-2)
	c.Text(x, y, width, "╭"+edge+"╮", border)
	c.Text(x, y+height-1, width, "╰"+edge+"╯", border)
	for row := y + 1; row < y+height-1; row++ {
		c.Text(x, row, 1, "│", border)
		c.Text(x+width-1, row, 1, "│", border)
	}
	c.Text(x+2, y, width-6, title, style(link, popupBG, true))
	c.Text(x+width-3, y, 1, scroll, style(link, popupBG, true))
}

func (a *app) drawHelp(c *screen.Canvas) {
	w, h := c.Size()
	width := popupWidth(w)
	contentWidth := width - 4
	rows := a.helpRows(contentWidth)
	// Keep the search box still as the result count changes.
	page := helpPageSize(h)
	visible := min(len(rows), page)
	height := page + 3
	x, y := a.popupPosition(c, width, height)
	a.helpTop = min(a.helpTop, len(rows)-visible)
	title := a.tr(" キー操作 ", " Keyboard shortcuts ")
	if screen.TextWidth(title) > width-6 {
		title = a.tr(" ヘルプ ", " Help ")
	}
	if a.helpSearch.active {
		title = a.helpSearch.title(width - 6)
	}
	drawPopupFrame(c, x, y, width, height, title, scrollIndicator(a.helpTop, len(rows), visible))

	for i, row := range rows[a.helpTop : a.helpTop+visible] {
		rowY := y + 1 + i
		if row.section {
			c.Text(x+2, rowY, contentWidth, row.text, style(link, popupBG, true))
			continue
		}
		keyWidth := screen.TextWidth(row.keys)
		c.Text(x+2+keyWidth, rowY, contentWidth-keyWidth, row.text, style(ink, popupBG, false))
		c.Text(x+2, rowY, keyWidth, row.keys, style(muted, popupBG, true))
	}
	c.Text(x+1, y+height-2, width-2, a.helpHint(width-2), style(link, popupBG, false))
}

var actionsHelp = []helpGroup{
	{message{"Actions", "Actions"}, []helpBinding{
		{"h", message{"1階層戻る", "Go back one level"}},
		{"Tab / :prs", message{"PR 画面へ移動", "Switch to pull requests"}},
		{": / Ctrl+P", message{"コマンドパレット", "Command palette"}},
		{"a", message{"再実行・キャンセル・手動実行", "Re-run, cancel or dispatch"}},
		{"Enter / l", message{"実行 → ジョブ → ログ", "Run → jobs → log"}},
		{"j / k · gg / G", message{"移動・先頭 / 末尾", "Move · first / last"}},
		{"/", message{"名前・ブランチ・結果で検索", "Filter by name, branch or result"}},
		{"branch:main", message{"ブランチ名全体に一致", "Match a whole branch name"}},
		{"branch:feature/*", message{"パターンで絞る", "Match a branch pattern"}},
		{"#182 · sha:abc", message{"実行番号・SHAで検索", "Run number or SHA prefix"}},
		{"workflow:ci", message{"ワークフロー名で絞る", "Match a workflow name"}},
		{"status:failure", message{"失敗だけ表示。空白で条件を追加", "Failures only. Combine terms with spaces"}},
		{"7m 32s", message{"完了したワークフローの所要時間は概算", "Completed workflow durations are estimates"}},
		{"r", message{"表示中の一覧を更新", "Refresh this list"}},
		{"o / y", message{"GitHubで開く / URLをコピー", "Open on GitHub / copy URL"}},
		{"Esc", message{"検索を解除・前の画面に戻る", "Clear filter or go back"}},
		{"? / q", message{"ヘルプ / 終了", "Help / quit"}},
	}},
	syncHelp,
}

var actionsLogHelp = []helpGroup{
	{logHelpTitle, []helpBinding{
		{": / Ctrl+P", message{"コマンドパレット", "Command palette"}},
		{withCommand(sendCI), message{"失敗ログを指定先へ共有（auto 不可）", "Share failure with an explicit target (no auto)"}},
		{"j / k · gg / G", message{"移動・先頭 / 末尾", "Scroll · first / last"}},
		{"/ · n / N", message{"検索・次 / 前の一致", "Find · next / previous match"}},
		{"[e / ]e", message{"前 / 次のエラー", "Previous / next error"}},
		{commandName(showContext), keymap.byAction[showContext].description},
		{"r", message{"ログを再取得", "Reload log"}},
		{"o / y", message{"GitHubで開く / URLをコピー", "Open job on GitHub / copy URL"}},
		{"z", message{"最大化・元に戻す", "Zoom / restore"}},
		{"h / Esc", message{"ジョブ一覧へ戻る", "Return to jobs"}},
		{"? / q", message{"ヘルプ / 終了", "Help / quit"}},
	}},
	syncHelp,
}
