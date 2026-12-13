package reviewui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func (a *app) visible() []review.PR {
	var visible []review.PR
	for _, pr := range a.prs {
		if a.matchesPR(pr) {
			visible = append(visible, pr)
		}
	}
	return visible
}

func (a *app) matchesPR(pr review.PR) bool {
	if a.query != "" {
		return strings.Contains(strings.ToLower(fmt.Sprintf("#%d %s @%s", pr.Number, pr.Title, pr.Author)), a.query)
	}
	return a.View.Filter == review.All || a.View.Filter == pr.State()
}

func (a *app) focusList() {
	a.detailFocus = false
	if a.tab == checksTab && a.checkView == historyPane {
		a.checkView = summaryPane
	}
	a.reconcileAfterRefresh()
}

// A PR may leave the filter while its details are still open. Also check
// when returning to the list, where the replacement first becomes visible.
func (a *app) reconcileAfterRefresh() {
	previous := a.selected
	a.reconcile()
	if previous != 0 && previous != a.selected {
		a.prReplaced = true
	}
}

func (a *app) focusDetail() bool {
	if a.selected == 0 {
		return false
	}
	a.prReplaced = false
	a.detailFocus = true
	if a.tab == checksTab {
		a.chooseInitialWorkflow()
	}
	return true
}

func (a *app) reconcile() {
	prs := a.visible()
	if slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == a.selected }) >= 0 {
		return
	}
	a.selected, a.listTop, a.detailTop = 0, 0, 0
	a.resetPagePositions()
	if len(prs) > 0 {
		a.selected = prs[0].Number
	} else {
		a.detailFocus = false
	}
}

func (a *app) move(key rune) {
	var page int
	if a.detailFocus {
		page = a.detailPageSize()
	} else {
		page, _ = a.listLayout(len(a.visible()))
	}
	offset := scrollOffset(key, page)
	if a.detailFocus {
		a.scrollDetail(offset)
	} else {
		a.moveSelection(offset, false)
	}
}

func (a *app) detailOffset() *int {
	var top *int
	switch a.tab {
	case checksTab:
		switch a.checkView {
		case historyPane:
			top = &a.historyTop
		case replayPane:
			top = &a.replay.top
		case graphPane:
			top = &a.graphTop
		case boothPane:
			top = &a.boothTop
		default:
			top = &a.checksTop
		}
	case conversationTab:
		top = &a.talkTop
	case filesTab:
		top = &a.fileTop
	default:
		top = &a.detailTop
	}
	return top
}

func (a *app) scrollDetail(offset int) {
	top := a.detailOffset()
	*top = max(0, *top+offset)
}

func scrollOffset(key rune, page int) int {
	return map[rune]int{term.Up: -1, term.Down: 1, 'k': -1, 'j': 1, term.PageUp: -page, term.PageDown: page,
		term.Home: -1 << 30, term.End: 1 << 30, 4: max(1, page/2), 21: -max(1, page/2), 6: page, 2: -page}[key]
}

func (a *app) moveSelection(offset int, cycle bool) {
	prs := a.visible()
	if len(prs) == 0 {
		return
	}
	index := slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == a.selected })
	nextIndex := min(len(prs)-1, max(0, index+offset))
	if cycle {
		nextIndex = (index + offset + len(prs)) % len(prs)
	}
	next := prs[nextIndex].Number
	if a.selected != next {
		a.prReplaced = false
		a.selected, a.detailTop = next, 0
		a.resetPagePositions()
	}
}
