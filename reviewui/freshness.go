package reviewui

import (
	"fmt"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

const highlightPeriod = 3 * time.Second

type checkID struct {
	pr             int
	run, job       int64
	workflow, name string
}

func identity(pr int, c review.Check) checkID {
	if c.JobID > 0 {
		return checkID{pr: pr, job: c.JobID}
	}
	return checkID{pr: pr, run: c.RunID, workflow: c.Workflow, name: c.Name}
}

func (a *app) trackChanges(next []review.PR, now time.Time) {
	prior, marks := a.changedChecks, a.motion.previous
	a.changedChecks, a.motion.previous = nil, nil
	if len(a.prs) == 0 {
		return
	}
	previous := make(map[checkID]review.Check)
	for _, pr := range a.prs {
		for _, c := range pr.Checks {
			previous[identity(pr.Number, c)] = c
		}
	}
	for _, pr := range next {
		for _, c := range pr.Checks {
			id := identity(pr.Number, c)
			until, mark := prior[id], marks[id]
			if old, ok := previous[id]; ok && (old.State != c.State || old.Outcome != c.Outcome) {
				until = now.Add(highlightPeriod)
				mark, _ = jobMark(review.Job{State: old.State, Outcome: old.Outcome})
			}
			if until.After(now) {
				if a.changedChecks == nil {
					a.changedChecks = make(map[checkID]time.Time)
					a.motion.previous = make(map[checkID]string)
				}
				a.changedChecks[id] = until
				a.motion.previous[id] = mark
			}
		}
	}
}

func (a *app) jobChanged(job review.Job) bool {
	for _, c := range job.Checks {
		if !a.changedChecks[identity(a.selected, c)].IsZero() {
			return true
		}
	}
	return false
}

// Wake when the age, countdown or change marker needs repainting.
func (a *app) freshnessTick(now time.Time) <-chan time.Time {
	var delay time.Duration
	paused := a.idleFor(now) >= pauseAfter
	if last := a.lastSync(); !paused && a.View.Source == "github" && !last.IsZero() {
		age := max(0, now.Sub(last))
		unit := time.Second
		if age >= time.Minute {
			unit = time.Minute
		}
		if age >= time.Hour {
			unit = time.Hour
		}
		delay = unit - age%unit
	}
	deadline := a.poll.next
	if a.poll.limited(now) {
		deadline = a.poll.limitedUntil
	}
	if left := deadline.Sub(now); left > 0 && (!paused || a.poll.limited(now)) {
		// Align ticks with the countdown, including a partial last second.
		delay = (left-time.Nanosecond)%time.Second + time.Nanosecond
	}
	if left := a.retry.due.Sub(now); !a.retry.due.IsZero() {
		tick := max(time.Nanosecond, (left-time.Nanosecond)%time.Second+time.Nanosecond)
		if delay == 0 || tick < delay {
			delay = tick
		}
	}
	for _, until := range a.changedChecks {
		if delay == 0 || until.Sub(now) < delay {
			delay = max(time.Nanosecond, until.Sub(now))
		}
	}
	if !paused && !a.helpOpen {
		if tick := a.runs.clockDelay(now, a.width, a.height); tick > 0 && (delay == 0 || delay > tick) {
			delay = tick
		}
		if a.motion.active && !a.quota.open && a.prompt == noPrompt {
			tick := motionInterval - time.Duration(now.Nanosecond())%motionInterval
			if delay == 0 || tick < delay {
				delay = tick
			}
		}
	}
	if left := a.syncState.noticeUntil.Sub(now); left > 0 && (delay == 0 || left < delay) {
		delay = left
	}
	if delay == 0 {
		return nil
	}
	return time.After(delay)
}

func (a *app) freshnessLabel(now time.Time, room int) (string, int) {
	if a.View.Source != "github" || (a.jobLog != nil && a.jobLog.repository && a.WatchCI == 0) {
		return "", muted
	}
	age := ""
	if last := a.lastSync(); !last.IsZero() {
		elapsed := max(0, now.Sub(last))
		switch {
		case elapsed >= time.Hour:
			age = fmt.Sprintf("%dh", elapsed/time.Hour)
		case elapsed >= time.Minute:
			age = fmt.Sprintf("%dm", elapsed/time.Minute)
		default:
			age = fmt.Sprintf("%ds", elapsed/time.Second)
		}
	}
	if a.syncFailed() && a.poll.next.IsZero() && !a.poll.limited(now) {
		label := a.tr("! 更新失敗", "! Refresh failed")
		if age != "" {
			label += " " + age
		}
		if screen.TextWidth(label) > room {
			label = "!"
			if age != "" && len(age)+2 <= room {
				label += " " + age
			}
		}
		return label, red
	}
	if age == "" {
		return "", muted
	}
	if len(age)+2 > room {
		return age, muted
	}
	return "↻ " + age, muted
}
