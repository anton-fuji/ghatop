package reviewui

import (
	"fmt"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) drawTabs(c *screen.Canvas, x, y, w int) {
	labels := []string{
		a.tr("1 概要", "1 Overview"), a.tr("2 会話", "2 Conversation"),
		a.tr("3 変更ファイル", "3 Files changed"), a.tr("4 チェック", "4 Checks"),
	}
	if w < 57 {
		labels = []string{a.tr("1 概要", "1 PR"), a.tr("2 会話", "2 Talk"),
			a.tr("3 差分", "3 Diff"), "4 CI"}
	}
	if w < 33 {
		labels = []string{"1 PR", a.tr("2 話", "2 Talk"), a.tr("3 差", "3 Diff"), "4 CI"}
	}
	if w < 23 {
		labels = []string{"1", "2", "3", "4"}
	}
	pos := x + 1
	for i, label := range labels {
		fg, bg := muted, base
		activeTab := a.tab == pageTab(i)
		length := min(screen.TextWidth(label), x+w-pos)
		if length < 1 {
			break
		}
		if activeTab {
			fg, bg = link, active
		}
		c.Text(pos, y, length, label, style(fg, bg, activeTab))
		pos += length + 1
	}
}

func (a *app) content(tab pageTab, number int) (pageData, string) {
	data, ok := a.pages[pageKey{tab: tab, pr: number}]
	switch {
	case !ok:
		return data, a.tr("読み込み中", "Loading")
	case data.err != nil:
		return data, a.tr("取得できません · r 再取得", "Unavailable · r retry")
	default:
		return data, ""
	}
}

func (a *app) drawConversation(c *screen.Canvas, x, y, w, h int, pr review.PR) {
	data, status := a.content(conversationTab, pr.Number)
	if status != "" {
		c.Text(x+2, y, w-4, status, style(muted, base, false))
		return
	}
	var rows []detailLine
	add := func(author, body, reviewState, date string) {
		title := "@" + author
		if author == "" {
			title = a.tr("ユーザー", "User")
		}
		if reviewState != "" {
			title += "  /  " + reviewState
		}
		if date != "" {
			title += "  /  " + date
		}
		rows = append(rows, detailLine{text: title, fg: link, bold: true})
		if body != "" {
			for _, row := range screen.WrapWords(body, w-4) {
				rows = append(rows, detailLine{text: row, fg: ink})
			}
		}
		rows = append(rows, detailLine{})
	}
	description := data.conversation.Description
	if description == "" {
		description = a.tr("説明なし", "No description")
	}
	add(pr.Author, description, "", "")
	for _, entry := range data.conversation.Entries {
		var date string
		if !entry.Time.IsZero() {
			date = entry.Time.Local().Format("01-02 15:04")
		}
		state := entry.Review
		switch state {
		case "COMMENTED":
			state = a.tr("レビューコメント", "Review comment")
		case "DISMISSED":
			state = a.tr("レビュー取り消し", "Review dismissed")
		case "":
		default:
			state = a.reviewState(state)
		}
		add(entry.Author, entry.Body, state, date)
	}
	a.talkTop = min(a.talkTop, max(0, len(rows)-h))
	for index, row := range rows[a.talkTop:min(len(rows), a.talkTop+h)] {
		c.Text(x+2, y+index, w-4, row.text, style(row.fg, base, row.bold))
	}
}

func (a *app) drawFiles(c *screen.Canvas, x, y, w, h int, pr review.PR) {
	data, status := a.content(filesTab, pr.Number)
	if status != "" {
		c.Text(x+2, y, w-4, status, style(muted, base, false))
		return
	}
	if len(data.files) == 0 {
		c.Text(x+2, y, w-4, a.tr("変更ファイルなし", "No changed files"), style(muted, base, false))
		return
	}
	a.fileIndex = min(a.fileIndex, len(data.files)-1)
	file := data.files[a.fileIndex]
	if w >= 74 {
		rail := min(33, w/3)
		a.drawFileList(c, x, y, rail, h, data.files)
		x, w = x+rail+1, w-rail-1
	}
	count := fmt.Sprintf("[ ] %d/%d", a.fileIndex+1, len(data.files))
	if pr.ChangedFiles > len(data.files) {
		count = fmt.Sprintf(a.tr("%s  ·  全%d件", "%s  ·  %d total"), count, pr.ChangedFiles)
	}
	count += fmt.Sprintf("  +%d −%d", file.Additions, file.Deletions)
	c.Text(x+2, y, w-4, count, style(muted, base, false))
	if h < 2 {
		return
	}
	filename := file.Filename
	if file.PreviousFilename != "" {
		filename = file.PreviousFilename + " → " + filename
	}
	c.Text(x+2, y+1, w-4, screen.TailText(filename, w-4), style(link, base, true))
	if h < 3 {
		return
	}
	if file.Patch == "" {
		c.Text(x+2, y+2, w-4, a.tr("このファイルの差分は取得できません", "No patch available for this file"), style(muted, base, false))
		return
	}
	a.drawPatch(c, x+2, y+2, w-4, h-2, file.Patch)
}

func (a *app) drawFileList(c *screen.Canvas, x, y, w, h int, files []review.ChangedFile) {
	start := max(0, a.fileIndex-h+1)
	for i, file := range files[start:min(len(files), start+h)] {
		bg := base
		if i+start == a.fileIndex {
			bg = active
			c.Fill(x, y+i, w, 1, style(ink, bg, false))
		}
		mark, color := "M", yellow
		switch file.Status {
		case "added":
			mark, color = "+", green
		case "removed":
			mark, color = "−", red
		case "renamed":
			mark, color = "›", link
		}
		c.Text(x+1, y+i, 1, mark, style(color, bg, true))
		c.Text(x+3, y+i, w-4, screen.TailText(file.Filename, w-4), style(ink, bg, i+start == a.fileIndex))
	}
}
