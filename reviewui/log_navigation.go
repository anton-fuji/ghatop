package reviewui

import (
	"fmt"
	"regexp"
	"slices"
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
		before := v.bracket
		v.bracket, v.timeout = 0, nil
		if key == 'e' {
			a.jumpError(before == '[')
			return true
		}
		if key != 27 {
			a.handleJobLogKey(before)
		}
	}
	if (key == '[' || key == ']') && a.prompt == noPrompt && !a.helpOpen && a.prefix == 0 {
		v.bracket = key
		v.timeout = time.After(400 * time.Millisecond)
		return true
	}
	return false
}

func (a *app) finishLogChord() {
	v := a.jobLog
	key := v.bracket
	v.bracket, v.timeout = 0, nil
	a.handleJobLogKey(key)
}

var (
	sourcePos = regexp.MustCompile(`(?:^|[ (\t])([^():\s]+\.[a-zA-Z0-9_]+):([0-9]+)(?::[0-9]+)?(?:$|[: )\t])`)
	githubPos = regexp.MustCompile(`(?:^|[ ,])file=([^,]+),[^:]*?line=([0-9]+)`)
	pythonPos = regexp.MustCompile(`File "([^"]+)", line ([0-9]+)`)
)

func sourceLocation(line string) string {
	for _, pattern := range []*regexp.Regexp{sourcePos, githubPos, pythonPos} {
		if m := pattern.FindStringSubmatch(line); m != nil {
			return m[1] + ":" + m[2]
		}
	}
	return ""
}

func (v *jobLogView) indexErrors(log review.JobLog) {
	v.errors = nil
	v.errorIndex = -1
	for n, line := range log.Lines {
		if logDiagnostic(line) {
			v.errors = append(v.errors, n)
		}
	}
	if len(v.errors) > 0 {
		i, _ := slices.BinarySearch(v.errors, log.FailedLine)
		if i < len(v.errors) {
			v.errorIndex = i
		}
	}
}

func (v *jobLogView) errorLabel(log review.JobLog) string {
	if v.errorIndex < 0 || v.errorIndex >= len(v.errors) {
		return ""
	}
	line := v.errors[v.errorIndex]
	label := fmt.Sprintf("! %d/%d", v.errorIndex+1, len(v.errors))
	if loc := sourceLocation(log.Lines[line]); loc != "" {
		return label + "  " + loc
	}
	return label + "  L" + strconv.Itoa(line+1)
}

func (a *app) jumpError(back bool) {
	v := a.jobLog
	if len(v.errors) == 0 || len(v.rows) == 0 {
		a.status = message{"エラー行なし", "No error lines"}
		return
	}
	i := v.errorIndex
	if i < 0 {
		line := v.rows[min(v.top, len(v.rows)-1)].line
		if v.match >= 0 {
			line = v.match
		}
		pos, found := slices.BinarySearch(v.errors, line)
		i = pos
		if !back && !found {
			i--
		}
	}
	if back {
		i--
	} else {
		i++
	}
	v.errorIndex = (i + len(v.errors)) % len(v.errors)
	v.match = v.errors[v.errorIndex]
	v.top = max(0, v.rowAt(v.match)-min(2, max(0, a.height-a.logStart()-3)))
	a.status = message{}
}

func logDiagnostic(line string) bool {
	return logErrorLine(line) || sourcePos.MatchString(line) || pythonPos.MatchString(line) || githubPos.MatchString(line)
}
