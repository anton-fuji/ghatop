package reviewui

import (
	"fmt"
	"strconv"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

// A lone bracket still switches matrix jobs. Wait only in the log viewer;
// a second key resolves the sequence before any new log request starts.
func (a *app) logChord(key rune) bool {
	v := a.jobLog
	if v == nil {
		return false
	}
	if v.bracket != 0 {
		before, count := v.takeBracket()
		if key == 'e' {
			if _, changed := a.bind.logs.keys[stroke{before, 'e'}]; !changed {
				a.jumpError(before == '[', count)
			}
			return true
		}
		if key == 27 {
			return true
		}
		a.handleJobLogKey(before)
	}
	if (key == '[' || key == ']') && a.prompt == noPrompt && !a.helpOpen && a.prefix == 0 {
		v.bracket, v.bracketCount = key, max(1, a.count)
		a.count = 0
		v.timeout = time.After(400 * time.Millisecond)
		return true
	}
	return false
}

func (v *jobLogView) takeBracket() (rune, int) {
	key, count := v.bracket, v.bracketCount
	v.bracket, v.bracketCount, v.timeout = 0, 0, nil
	return key, count
}

func (a *app) finishLogChord() {
	key, _ := a.jobLog.takeBracket()
	a.handleJobLogKey(key)
}

func sourceLocation(line string) string { return review.JobLogLocation(line) }

func (v *jobLogView) errorLabel(log review.JobLog) string {
	if v.ErrorIndex < 0 || v.ErrorIndex >= len(v.Errors) {
		return ""
	}
	line := v.Errors[v.ErrorIndex]
	label := fmt.Sprintf("! %d/%d", v.ErrorIndex+1, len(v.Errors))
	if loc := sourceLocation(log.Lines[line]); loc != "" {
		return label + "  " + loc
	}
	return label + "  L" + strconv.Itoa(log.OmittedBefore+line+1)
}

func (a *app) jumpError(back bool, count int) {
	if back {
		count = -count
	}
	if !a.jobLog.JumpError(count, a.height-a.logStart()-2) {
		a.status = message{"エラー行なし", "No error lines"}
		return
	}
	a.status = message{}
}
