package reviewui

import (
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func replayClock(d time.Duration) string {
	s := max(0, int64(d/time.Second))
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func replayPageRows(width, height int) int {
	if width >= 64 && height >= 7 {
		return height - 2 // scrubber and time ruler
	}
	return max(0, height-1)
}

// The first and last cells correspond to zero and the full duration, respectively.
func replayColumn(at, duration time.Duration, width int) int {
	if duration <= 0 || width < 2 {
		return 0
	}
	return int(float64(min(duration, max(0, at)))/float64(duration)*float64(width-1) + 0.5)
}

func (a *app) drawReplay(c *screen.Canvas, x, y, width, height int, data review.Replay) {
	r := &a.replay
	r.track = image.Rectangle{}
	if height < 1 || width < 8 {
		return
	}
	if len(data.Jobs) == 0 {
		c.Text(x+2, y, width-4, a.tr("ジョブなし", "No jobs"), style(muted, base, false))
		return
	}
	rows := replayPageRows(width, height)
	if a.local.query != "" {
		for i, job := range data.Jobs {
			a.local.add(i, job.Name, "")
		}
		a.local.reveal(&r.top, rows, width)
	}
	r.top = max(0, min(r.top, len(data.Jobs)-rows))
	at := max(0, min(r.position, data.Duration))
	x, width = x+2, width-4
	icon, label := "Ⅱ", a.tr("一時停止", "Paused")
	if at == data.Duration && data.Duration > 0 {
		icon, label = "■", a.tr("再生終了", "End")
	} else if r.playing {
		icon, label = "▶", a.tr("再生中", "Playing")
	}
	// Reserve the full clock width even before crossing the one-hour mark.
	total := replayClock(data.Duration)
	gap, name := " / ", max(21, min(36, width/3))
	if width < 36 {
		gap, name = "/", 15
	}
	name = min(width-4, max(name, 3+2*len(total)+len(gap)))
	clock := icon + " " + replayClock(at) + gap + total
	elapsed := 0
	if width >= 60 {
		elapsed = 10
	}
	end := x + width - max(elapsed, 2)
	start := x + name
	head := start + replayColumn(at, data.Duration, end-start)
	c.Text(x, y, width-1, clock, style(link, base, true))
	c.Text(x+width-1, y, 1, scrollIndicator(r.top, len(data.Jobs), rows), style(link, base, true))
	if data.Duration > 0 && screen.TextWidth(clock) < name {
		r.track = image.Rect(start, y, end, y+1)
		c.Text(start, y, head-start, strings.Repeat("━", head-start), style(link, base, true))
		c.Text(head, y, 1, "●", style(link, base, true))
		horizontal(c, head+1, y, end-head-1, rule, base)
	}
	if elapsed > 0 {
		c.Text(end+1, y, elapsed-2, label, style(ink, base, true))
	}
	y++
	if rows == height-2 {
		c.Text(x, y, name-1, a.tr("ジョブ", "Job"), style(muted, base, true))
		c.Text(end+2, y, elapsed-2, a.tr("経過時間", "Elapsed"), style(muted, base, true))
		drawReplayRuler(c, start, y, end-start, data.Duration)
		y++
	}
	bar := replayBar{start, end - start, head, data.Duration}
	for i, job := range data.Jobs[r.top:min(len(data.Jobs), r.top+rows)] {
		row := y + i
		mark, fg := replayMark(job, at)
		duration := "—"
		if job.Started && at >= job.Start {
			duration = replayClock(min(job.End, at) - job.Start)
		}
		c.Text(x, row, 1, mark, style(fg, base, true))
		c.Text(x+2, row, name-3, screen.TailText(job.Name, name-3), a.local.rowStyle(r.top+i, style(ink, base, mark == "●" || mark == "×")))
		if elapsed > 0 {
			c.Text(end+2, row, elapsed-2, duration, style(fg, base, false))
		}
		if data.Duration > 0 {
			bar.draw(c, row, job, mark, fg)
		}
	}
	if width >= 60 && len(data.Jobs)+2 <= rows {
		a.drawReplayLegend(c, x, y+len(data.Jobs)+1, width, data.Jobs, at)
	}
}

func replayMark(job review.ReplayJob, at time.Duration) (string, int) {
	switch {
	case job.Finished && at >= job.End:
		return jobMark(review.Job{State: job.State, Outcome: job.Outcome})
	case job.Started && at >= job.Start:
		return "●", yellow
	default:
		return "○", muted
	}
}

func (a *app) drawReplayLegend(c *screen.Canvas, x, y, width int, jobs []review.ReplayJob, at time.Duration) {
	counts := map[string]int{}
	for _, job := range jobs {
		mark, _ := replayMark(job, at)
		counts[mark]++
	}
	for _, item := range []struct {
		mark, label string
		fg          int
	}{
		{"○", a.tr("待機中", "waiting"), muted},
		{"●", a.tr("実行中", "running"), yellow},
		{"✓", a.label(passedLabel), green},
		{"×", a.label(failedLabel), red},
		{"−", a.label(skippedLabel), muted},
		{"?", a.label(unknownLabel), muted},
	} {
		count := counts[item.mark]
		if count == 0 {
			continue
		}
		text := fmt.Sprintf("%s %d %s", item.mark, count, item.label)
		c.Text(x, y, width, text, style(item.fg, base, false))
		step := screen.TextWidth(text) + 3
		x, width = x+step, width-step
	}
}

func drawReplayRuler(c *screen.Canvas, x, y, w int, d time.Duration) {
	if d <= 0 {
		return
	}
	steps := max(1, min(4, w/(len(replayClock(d))+3)-1, int(d/time.Second)))
	for i := 0; i <= steps; i++ {
		at := d / time.Duration(steps) * time.Duration(i)
		if i == steps {
			at = d
		}
		tick := replayClock(at)
		offset := max(0, min(w-len(tick), replayColumn(at, d, w)-len(tick)/2))
		c.Text(x+offset, y, len(tick), tick, style(muted, base, false))
	}
}

type replayBar struct {
	start, width, head int
	total              time.Duration
}

// The dashed segment shows the recorded span ahead of the cursor. Report the
// actual outcome only after its timestamp, including jobs that never started.
func (bar replayBar) draw(c *screen.Canvas, row int, job review.ReplayJob, mark string, fg int) {
	head := bar.head
	c.Text(head, row, 1, "│", style(wire, base, false))
	right := bar.start + replayColumn(job.End, bar.total, bar.width)
	if job.Started {
		left := bar.start + replayColumn(job.Start, bar.total, bar.width)
		if right > head && left <= right {
			from := max(left, head+1)
			c.Text(from, row, right-from+1, strings.Repeat("┄", right-from+1), style(rule, base, false))
		}
		if past := min(head, right) - left; past > 0 {
			c.Text(left, row, past, strings.Repeat("━", past), style(fg, base, true))
		}
	}
	if mark != "○" {
		c.Text(min(head, right), row, 1, mark, style(fg, base, true))
	}
}
