package reviewui

import (
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

// Only the glyphs actually painted on this frame request another frame.
// The event loop shares its existing freshness timer with these animations.
const motionInterval = 200 * time.Millisecond

type motionState struct {
	phase    int
	active   bool
	previous map[checkID]string
}

func (m *motionState) begin(now time.Time) {
	m.phase = now.Nanosecond()/int(motionInterval) + now.Second()*int(time.Second/motionInterval)
	m.active = false
}

func (m *motionState) spinner() string {
	m.active = true
	frames := [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	return frames[m.phase%len(frames)]
}

func (a *app) runningCheck(c review.Check) bool {
	return c.State == review.Pending && (strings.EqualFold(c.Outcome, "in_progress") || a.View.Source == "demo" && c.Outcome == "")
}

func (a *app) runningJob(job review.Job) bool {
	if job.State != review.Pending {
		return false
	}
	if strings.EqualFold(job.Outcome, "in_progress") {
		return true
	}
	for _, c := range job.Checks {
		if a.runningCheck(c) {
			return true
		}
	}
	return false
}

// An aggregate matrix job can retain the same status when one instance
// changes. Show the star, but never compare an instance with the aggregate.
func (a *app) previousMark(job review.Job) string {
	if len(job.Checks) != 1 {
		return ""
	}
	return a.motion.previous[identity(a.selected, job.Checks[0])]
}
