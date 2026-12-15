package reviewui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

const quotaTTL = 5 * time.Minute

type quotaResult struct {
	data review.APIQuota
	err  error
}

type quotaState struct {
	open               bool
	pending            <-chan quotaResult
	requested, sampled time.Time
	data               review.APIQuota
	failed             bool
}

func (a *app) requestQuota(ctx context.Context, force bool) {
	q := &a.quota
	now := time.Now()
	if q.pending != nil || a.poll.limited(now) || (!force && now.Sub(q.requested) < quotaTTL) {
		return
	}
	if a.View.Source != "github" || a.Sources["github"] != nil {
		return
	}
	q.requested = now
	ch := make(chan quotaResult, 1)
	q.pending = ch
	go func() {
		request, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		data, err := review.ReadAPIQuota(request)
		ch <- quotaResult{data, err}
	}()
}

func (a *app) acceptQuota(result quotaResult) {
	q := &a.quota
	q.pending = nil
	q.failed = result.err != nil
	if q.failed {
		a.poll.throttle(time.Now(), result.err)
		return
	}
	q.data, q.sampled = result.data, time.Now()
}

func quotaLow(q review.Quota) bool { return *q.Remaining <= q.Limit/10 }

func quotaLabel(pct int, low bool) string {
	if pct == 10 && !low {
		return ">10%"
	}
	return fmt.Sprintf("%d%%", pct)
}

func quotaPercent(q review.Quota) int {
	if *q.Remaining == 0 {
		return 0
	}
	return max(1, int(100*float64(*q.Remaining)/float64(q.Limit)))
}

func (a *app) drawQuotaHint(c *screen.Canvas, start, end int, source string) int {
	q := a.quota
	now := time.Now()
	if a.View.Source != "github" || q.failed || now.Sub(q.sampled) >= quotaTTL || a.poll.limited(now) || a.refreshFailed || a.loading || a.width < splitAt {
		return end
	}
	pct := 101
	for _, v := range []review.Quota{q.data.REST, q.data.GraphQL} {
		if v.Valid() && (v.Reset <= 0 || v.Reset > now.Unix()) {
			pct = min(pct, quotaPercent(v))
		}
	}
	if pct > 100 {
		return end
	}
	low := a.lowQuota(now)
	label := "API " + quotaLabel(pct, low)
	fg := muted
	if low {
		label = "! " + label
		fg = yellow
	}
	free := end - start - screen.TextWidth(source) - 2
	if free < len(label) {
		return end
	}
	if free >= len(label)+20 {
		n := (pct*8 + 50) / 100
		label += " " + strings.Repeat("━", n) + strings.Repeat("─", 8-n)
	}
	size := screen.TextWidth(label)
	x := end + 2 - size
	c.Text(x, 0, size, label, style(fg, chrome, low))
	if a.prompt == noPrompt && !a.helpOpen && !a.titleOpen {
		a.mouse.add(x, 0, size, 1, mouseTarget{key: showAPI})
	}
	return end - size - 2
}

func (a *app) drawQuota(c *screen.Canvas) {
	w, h := c.Size()
	width, height := min(58, w-2), min(10, h-3)
	x, y := a.popupPosition(c, width, height)
	q := a.quota
	title := a.tr("API 残量", "API quota")
	if a.View.Source == "demo" {
		title = a.tr("API 残量 · デモ", "API quota · Demo")
	}
	drawPopupFrame(c, x, y, width, height, title, "")
	left, room := x+2, width-4
	data := q.data
	now := time.Now()
	sample := q.sampled
	if a.View.Source == "demo" {
		rest, gql := 4821, 3980
		sample = now
		data = review.APIQuota{REST: review.Quota{Remaining: &rest, Limit: 5000}, GraphQL: review.Quota{Remaining: &gql, Limit: 5000}}
	}
	stride := 1
	if height >= 8 {
		stride = 2
	}
	for i, b := range []struct {
		name  string
		value review.Quota
	}{{"REST", data.REST}, {"GraphQL", data.GraphQL}} {
		row := y + 1 + i*stride
		label, fg := b.name+"  —", muted
		v := b.value
		if v.Valid() {
			pct := quotaLabel(quotaPercent(v), quotaLow(v))
			fg = ink
			if quotaLow(v) {
				fg = yellow
			}
			label = fmt.Sprintf("%-7s %d/%d", b.name, *v.Remaining, v.Limit)
			if len(label) > room {
				label = b.name + " " + pct
			} else if room >= 26 {
				label += fmt.Sprintf("  %4s", pct)
			}
			if stride == 2 && v.Reset > 0 {
				reset := time.Unix(v.Reset, 0).Local().Format("15:04:05")
				c.Text(left, row+1, room, a.tr("リセット ", "Reset ")+reset, style(muted, popupBG, false))
			}
		}
		c.Text(left, row, room, label, style(fg, popupBG, true))
	}
	info := a.tr("残量不明", "Unavailable")
	if !sample.IsZero() {
		info = a.tr("取得 ", "As of ") + sample.Local().Format("15:04:05")
	}
	switch {
	case a.poll.limited(now):
		info = a.limitNotice(width, now)
	case q.pending != nil:
		info = a.tr("照会中…", "Loading…")
	case q.failed:
		info = a.tr("取得失敗", "Fetch failed")
		if !sample.IsZero() {
			info = a.tr("前回 ", "Stale ") + sample.Format("15:04:05")
		}
	}
	c.Text(left, y+height-3, room, info, style(muted, popupBG, false))
	if height >= 10 {
		c.Text(left, y+height-4, room, a.tr("上部には残り割合が低い方を表示", "Header shows the lower remaining percentage"), style(muted, popupBG, false))
	}
	hint := a.tr("r 更新  Esc 戻る", "r Refresh  Esc")
	if a.poll.limited(now) || a.View.Source != "github" {
		hint = a.tr("Esc 戻る", "Esc Back")
	}
	c.Text(left, y+height-2, room, hint, style(link, popupBG, true))
}
