package reviewui

import (
	"fmt"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) drawTabs(c *screen.Canvas, x, y, w int, underline bool) (activeX, activeWidth int) {
	labels := a.tabLabels(w)
	pad := 0
	if w >= 60 {
		pad = 1
	}
	pos := x + 1
	for i, label := range labels {
		key := fmt.Sprint(i + 1)
		length := 1
		if label != "" {
			length += 1 + screen.TextWidth(label)
		}
		span := length + 2*pad
		if pos+span > x+w {
			break
		}
		a.mouse.add(pos, y, span, 1, mouseTarget{key: rune('1' + i)})
		fg, bg := muted, base
		focused := a.tab == pageTab(i)
		if focused {
			fg, bg = tabFG, tabBG
			activeX, activeWidth = pos, span
			c.Fill(pos, y, span, 1, style(fg, bg, false))
			if !underline || w < 34 {
				c.Text(pos-1, y, 1, "›", style(tabKeyFG, base, true))
			}
		}
		keyColor := muted
		if focused {
			keyColor = tabKeyFG
		}
		c.Text(pos+pad, y, 1, key, style(keyColor, bg, true))
		if label != "" {
			c.Text(pos+pad+2, y, length-2, label, style(fg, bg, focused))
		}
		pos += span + 1
	}
	return activeX, activeWidth
}

func (a *app) content(tab pageTab, number int) (pageData, string) {
	data, ok := a.pages[pageKey{tab: tab, pr: number}]
	switch {
	case !ok:
		return data, a.tr("読み込み中", "Loading")
	case data.err != nil:
		return data, a.bind.prs.hints(a.tr("取得できません · r 再取得", "Unavailable · r retry"))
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
		a.local.add(len(rows), title, "")
		rows = append(rows, detailLine{text: title, fg: link, bold: true})
		if body != "" {
			for line := range strings.SplitSeq(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
				parts := screen.WrapWords(line, w-4)
				a.local.wrapped(len(rows), line, parts)
				for _, row := range parts {
					rows = append(rows, detailLine{text: row, fg: ink})
				}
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
	a.local.reveal(&a.talkTop, h, w)
	a.talkTop = min(a.talkTop, max(0, len(rows)-h))
	for index, row := range rows[a.talkTop:min(len(rows), a.talkTop+h)] {
		bg := base
		if row.bold {
			bg = chrome
			c.Fill(x+1, y+index, w-2, 1, style(row.fg, bg, true))
		}
		if a.local.onRow(a.talkTop + index) {
			c.Text(x+1, y+index, 1, "›", style(selectionMarker, base, true))
		}
		c.Text(x+2, y+index, w-4, row.text, a.local.rowStyle(a.talkTop+index, style(row.fg, bg, row.bold)))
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
		for row := y; row < y+h; row++ {
			c.Text(x+rail, row, 1, "│", style(rule, base, false))
		}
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
	a.local.add(-1, filename, "")
	if h >= 3 && file.Patch != "" {
		a.drawPatch(c, x+2, y+2, w-4, h-2, file.Patch)
	} else {
		a.local.reveal(&a.fileTop, h, w)
	}
	c.Text(x+2, y+1, w-4, screen.TailText(filename, w-4), a.local.rowStyle(-1, style(link, base, true)))
	if h >= 3 && file.Patch == "" {
		c.Text(x+2, y+2, w-4, a.tr("このファイルの差分は取得できません", "No patch available for this file"), style(muted, base, false))
	}
}

func (a *app) drawFileList(c *screen.Canvas, x, y, w, h int, files []review.ChangedFile) {
	start := max(0, a.fileIndex-h+1)
	for i, file := range files[start:min(len(files), start+h)] {
		bg := base
		if i+start == a.fileIndex {
			bg = selectionBG
			c.Fill(x, y+i, w, 1, style(ink, bg, false))
			c.Text(x, y+i, 1, "▎", style(selectionMarker, bg, true))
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
