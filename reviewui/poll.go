package reviewui

import (
	"time"

	"github.com/anton-fuji/ghatop/review"
)

// One schedule for PR polling and CI watching. GitHub throttling also gates
// on-demand reads, while a failed poll alone never blocks a manual retry.
type pollSchedule struct {
	next         time.Time
	lastAttempt  time.Time
	limitedUntil time.Time
	failures     int
	limits       int
}

func (p *pollSchedule) limited(now time.Time) bool {
	return now.Before(p.limitedUntil)
}

func (p *pollSchedule) deadline() time.Time {
	if p.next.Before(p.limitedUntil) {
		return p.limitedUntil
	}
	return p.next
}

func (p *pollSchedule) tick() <-chan time.Time {
	if p.next.IsZero() {
		return nil
	}
	return time.After(time.Until(p.deadline()))
}

func (p *pollSchedule) throttle(now time.Time, err error) bool {
	reset, limited := review.RateLimitReset(err)
	if !limited {
		return false
	}
	// Secondary limits often have no retry headers in gh's diagnostics.
	if !reset.After(now) {
		reset = now.Add(min(15*time.Minute, time.Minute<<min(p.limits, 4)))
	}
	if reset.After(p.limitedUntil) {
		p.limitedUntil = reset
	}
	p.limits++
	return true
}

func (p *pollSchedule) finish(now time.Time, interval time.Duration, err error) {
	p.lastAttempt = now
	p.next = time.Time{}
	switch {
	case err == nil:
		p.failures = 0
		if !p.limited(now) {
			p.limits = 0
		}
	case p.throttle(now, err):
		if interval > 0 {
			p.next = p.limitedUntil
		}
		return
	default:
		p.failures++
		// Never shorten an explicitly longer polling interval.
		if interval < 5*time.Minute {
			interval = min(5*time.Minute, interval<<min(p.failures, 6))
		}
	}
	if interval > 0 {
		p.next = now.Add(interval)
	}
}

// A limit error on a detail page is temporary. Keep the error visible
// during cooldown and retry the visible page only when polling is enabled.
func (a *app) releaseLimit(now time.Time) {
	if a.poll.limitedUntil.IsZero() || a.poll.limited(now) {
		return
	}
	a.poll.limitedUntil = time.Time{}
	if a.pollInterval() == 0 {
		return
	}
	for key, page := range a.pages {
		if _, limited := review.RateLimitReset(page.err); limited {
			delete(a.pages, key)
		}
	}
}
