package reviewui

import (
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type detailLine struct {
	stats        *changeStats
	section      bool
	checkHeading bool
	stem         string
	dependency   string
	text         string
	action       string
	fg           int
	bold         bool
	mark         review.Filter
	outcome      string
	jobID        string
	failure      string
	job          bool
	selected     bool
	changed      bool
	running      bool
	previous     string
}

func (a *app) drawDetail(c *screen.Canvas, x, y, w, height int) {
	pr, ok := a.selectedPR()
	if !ok {
		a.pane(c, x, y, w, a.tr("PR詳細", "PR details"), a.detailFocus)
		return
	}
	a.local.hits = a.local.hits[:0]
	header := 0
	if !a.zoom.active {
		header = a.drawPRHeader(c, x, y, w, height, pr)
	}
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
	a.drawDetailRows(c, x, y, w, height, a.detailLines(pr), &a.detailTop)
}

func (a *app) drawDetailRows(c *screen.Canvas, x, y, w, height int, lines []detailLine, top *int) {
	tree := w >= 42 && !slices.ContainsFunc(lines, func(l detailLine) bool { return l.stem != "" && screen.TextWidth(l.text) > w-9 })
	*top = min(*top, max(0, len(lines)-height))
	for i, line := range lines[*top:min(len(lines), *top+height)] {
		row := y + i
		if line.stats != nil {
			drawChangeStats(c, x+2, row, w-4, line.stats, line.text)
		} else if line.section {
			c.Text(x+2, row, w-4, line.text, style(link, base, true))
			offset := screen.TextWidth(line.text) + 3
			horizontal(c, x+offset, row, w-offset-2, rule, base)
			if line.checkHeading {
				a.mouse.add(x+2, row, offset-3, 1, mouseTarget{key: '4'})
				a.drawCheckActions(c, x+offset, row, w-offset-3)
			}
		} else if line.job || line.mark != "" {
			if line.failure != "" {
				a.mouse.add(x+1, row, w-2, 1, mouseTarget{failure: line.failure})
			}
			if line.jobID != "" {
				a.mouse.add(x+1, row, w-2, 1, mouseTarget{job: line.jobID})
			}
			mark, color := jobMark(review.Job{State: line.mark, Outcome: line.outcome})
			bg := base
			if line.selected {
				bg = selectionBG
				c.Fill(x+1, row, w-2, 1, style(ink, bg, false))
				c.Text(x+1, row, 1, "›", style(selectionMarker, bg, true))
			}
			start := x + 2
			if tree && line.stem != "" {
				c.Text(start, row, 2, line.stem, style(rule, base, false))
				start += 3
			}
			if line.running {
				mark = a.motion.spinner()
			}
			c.Text(start, row, 1, mark, style(color, bg, true))
			if line.changed {
				c.Text(start+1, row, 1, "✦", style(yellow, bg, true))
				line.bold = true
			}
			textWidth := x + w - start - 4
			if actionWidth := screen.TextWidth(line.action); w >= 42 && actionWidth > 0 && screen.TextWidth(line.text)+actionWidth+2 <= textWidth {
				textWidth -= actionWidth + 2
				c.Text(x+w-2-actionWidth, row, actionWidth, line.action, style(link, bg, true))
			}
			if line.changed && line.previous != "" && line.previous != mark && screen.TextWidth(line.text)+5 <= textWidth {
				c.Text(start+2+textWidth-3, row, 3, line.previous+"→"+mark, style(color, bg, true))
			}
			c.Text(start+2, row, textWidth, line.text, a.local.rowStyle(*top+i, style(line.fg, bg, line.bold || line.selected)))
			if line.dependency != "" {
				offset := screen.TextWidth(line.text) - screen.TextWidth(line.dependency)
				c.Text(start+2+offset, row, textWidth-offset, line.dependency, style(muted, bg, false))
			}
		} else {
			c.Text(x+2, row, w-4, line.text, style(line.fg, base, line.bold))
		}
	}
}

func (a *app) detailLines(pr review.PR) []detailLine {
	lines := a.metadata(pr)
	if a.Agent == "auto" {
		lines = append([]detailLine{{text: a.routeLabel(pr), fg: link, bold: true}}, lines...)
	}
	add := func(label, value string, fg int) {
		if value == "" {
			value = "—"
		}
		lines = append(lines, detailLine{text: label + "  " + value, fg: fg})
	}
	infoAt := -1
	for _, field := range a.View.Details {
		if field != review.CI && infoAt < 0 {
			infoAt = len(lines)
		}
		switch field {
		case review.CI:
			lines = append(lines, detailLine{}, detailLine{text: a.label(checksLabel), section: true, checkHeading: true})
			if len(pr.Checks) == 0 {
				lines = append(lines, detailLine{text: a.label(noChecks), fg: muted})
				continue
			}
			lines = append(lines, detailLine{text: a.checkSummary(pr.Checks), fg: muted})
			checks := slices.Clone(pr.Checks)
			slices.SortStableFunc(checks, func(l, r review.Check) int {
				return checkPriority(review.Job{State: l.State, Outcome: l.Outcome}) - checkPriority(review.Job{State: r.State, Outcome: r.Outcome})
			})
			for i, check := range checks {
				name := check.Name
				if check.Workflow != "" && check.Workflow != name {
					name = check.Workflow + " / " + name
				}
				id := identity(pr.Number, check)
				line := detailLine{text: name, fg: ink, bold: check.State == review.Failing,
					mark: check.State, outcome: check.Outcome, running: a.runningCheck(check),
					changed: !a.changedChecks[id].IsZero(), previous: a.motion.previous[id]}
				switch {
				case len(checks) == 1:
					line.stem = "──"
				case i == 0:
					line.stem = "┌─"
				case i == len(checks)-1:
					line.stem = "└─"
				default:
					line.stem = "├─"
				}
				if check.State == review.Failing {
					line.failure = review.CIFailure{PRNumber: pr.Number, HeadOID: pr.HeadOID, Check: check}.Key()
				}
				lines = append(lines, line)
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
	secondary := a.secondaryMetadata(pr)
	if len(secondary) > 0 && a.height >= 22 && a.width >= splitAt {
		heading := detailLine{text: a.tr("PR情報", "PR details"), section: true}
		secondary[0] = heading
		// Group trailing fields such as the branch with the other metadata.
		if infoAt >= 0 && a.View.Details[0] == review.CI {
			lines = slices.Insert(lines, infoAt, heading)
			secondary = secondary[1:]
		}
	}
	return append(lines, secondary...)
}

// Fit complete, clickable shortcuts into the section rule.
func (a *app) drawCheckActions(c *screen.Canvas, x, y, width int) {
	actions := []struct {
		key   rune
		label string
	}{
		{'4', a.paletteShortcut('4') + a.tr(" 詳細", " Details")},
		{toggleGraph, a.bind.prs.hints(a.label(graphHint))},
		{toggleReplay, a.bind.prs.hints(a.label(replayHint))},
		{toggleHistory, a.bind.prs.hints(a.label(historyHint))},
	}
	used := 0
	for i, item := range actions {
		n := screen.TextWidth(item.label) + 2
		if used+n+3 > width {
			actions = actions[:i]
			break
		}
		used += n
	}
	x += width - used
	for _, item := range actions {
		text := " " + item.label + " "
		size := screen.TextWidth(text)
		c.Text(x, y, size, text, style(link, base, true))
		a.mouse.add(x, y, size, 1, mouseTarget{key: item.key})
		x += size
	}
}
