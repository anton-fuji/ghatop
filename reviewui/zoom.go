package reviewui

import (
	"fmt"

	"github.com/anton-fuji/ghatop/screen"
)

// An enlarged viewport can clamp the last page backwards. Remember the
// unclamped position until the user scrolls or switches to a different pane.
type zoomState struct {
	active            bool
	top               *int
	original, clamped int
	pr, run, file     int
}

func (a *app) zoomTop() *int {
	if a.jobLog != nil {
		return &a.jobLog.Top
	}
	if !a.detailFocus {
		return &a.listTop
	}
	return a.detailOffset()
}

func (a *app) toggleZoom() {
	a.cancelPointer()
	z := &a.zoom
	if z.active {
		if z.top != nil && z.top == a.zoomTop() && z.pr == a.selected && z.run == a.workflowIndex && z.file == a.fileIndex && *z.top == z.clamped {
			*z.top = z.original
		}
		*z = zoomState{}
		return
	}
	top := a.zoomTop()
	*z = zoomState{active: true, top: top, original: *top, clamped: -1, pr: a.selected, run: a.workflowIndex, file: a.fileIndex}
}

func (a *app) zoomList() bool {
	return a.zoom.active && !a.detailFocus && a.jobLog == nil && !a.titleOpen
}

func (a *app) drawZoomCaption(c *screen.Canvas, w int) {
	label := a.restoreLabel()
	size := screen.TextWidth(label)
	room := w - 7 - size
	caption := ""
	if a.jobLog != nil {
		target := a.jobLog.target()
		caption = fmt.Sprintf("#%d  ", target.PRNumber)
		if a.jobLog.repository {
			caption = fmt.Sprintf("Run %d  ", target.Check.RunID)
		}
		if len(a.jobLog.targets) > 1 {
			caption += fmt.Sprintf("%d/%d  ", a.jobLog.index+1, len(a.jobLog.targets))
		}
		caption += screen.TailText(target.Check.Name, max(1, room-len(caption)))
	} else if pr, ok := a.selectedPR(); ok {
		caption = fmt.Sprintf("#%d  %s", pr.Number, pr.Title)
	}
	c.Fill(2, 1, w-4, 1, style(ink, base, false))
	c.Text(3, 1, room, caption, style(ink, base, true))
	a.drawRestore(c, label, w-size-3, base)
}

func (a *app) restoreLabel() string {
	return a.scopeKeys().label("z") + " ↙"
}

func (a *app) drawRestore(c *screen.Canvas, label string, x, bg int) {
	size := screen.TextWidth(label)
	c.Text(x, 1, size, label, style(link, bg, true))
	a.mouse.add(x, 1, size, 1, mouseTarget{key: 'z'})
}

func (a *app) logStart() int {
	if a.zoom.active {
		return 3
	}
	return logBodyTop
}
