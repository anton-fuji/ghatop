package reviewui

import (
	"context"
	"strings"

	"github.com/anton-fuji/ghatop/review"
)

// Keep the original log and its navigation state while the comparison loads.
// The branch and workflow belong to the opened job, even after a refresh.
func (a *app) toggleFailureDiff() {
	v := a.jobLog
	a.status = message{}
	if v.original != nil {
		if a.zoom.top == &v.top {
			a.zoom.top = nil
		}
		delete(a.pages, v.key())
		a.jobLog = v.original
		return
	}
	raw, ok := a.pages[v.key()]
	if !ok || raw.err != nil || len(raw.log.Lines) == 0 {
		a.status = message{"ログ取得後に gd", "Load a log before gd"}
		return
	}
	a.jobLog = &jobLogView{targets: v.targets, index: v.index, match: -1, errorIndex: -1, original: v}
}

func (v *jobLogView) comparison(view review.View, current review.JobLog) func(context.Context) pageData {
	original := v.original
	check := v.target().Check
	pr, workflow := original.pr, original.workflow
	return func(ctx context.Context) pageData {
		log, err := review.LoadFailureDiff(ctx, view, pr, workflow, check, current)
		// Land on the new diagnostic rather than unchanged context in short windows.
		first := -1
		for i, line := range log.Lines {
			if text, ok := strings.CutPrefix(line, "+ "); ok {
				if first < 0 {
					first = i
				}
				if logDiagnostic(text) {
					first = i
					break
				}
			}
		}
		if first >= 0 {
			log.FailedLine = first
		}
		return pageData{log: log, err: err}
	}
}
