package reviewui

import "github.com/anton-fuji/ghatop/review"

// The clipboard preview and manual delivery must respect the same selection.
// An open log stays pinned to its job even when the Checks list changes.
func (a *app) failureSelectionIssue() message {
	if a.prReplaced {
		return message{"PRを選び直してください", "Select a PR again"}
	}
	if a.jobLog == nil && a.detailFocus && a.tab == checksTab && a.runReplaced {
		return message{"実行が変わりました · 4 または [ ] で選び直す", "Workflow changed · select it again with 4 or [ ]"}
	}
	return message{}
}

func (a *app) selectedFailures() []review.CIFailure {
	if a.failureSelectionIssue() != (message{}) || (a.jobLog != nil && a.jobLog.repository) {
		return nil
	}
	if a.jobLog != nil {
		data, loaded := a.pages[a.jobLog.key()]
		if !loaded || data.err != nil {
			return nil
		}
		target := a.jobLog.target()
		if orig := a.jobLog.original; orig != nil {
			raw, ok := a.pages[orig.key()]
			if !ok || raw.err != nil {
				return nil
			}
			target.BaselineRunID, target.BaselineJobID = data.log.BaselineRunID, data.log.BaselineJobID
			data = raw
		}
		target.FailedStep = data.log.FailedStep
		return []review.CIFailure{target}
	}
	pr, ok := a.selectedPR()
	if !ok {
		return nil
	}
	failures := review.CIFailures([]review.PR{pr})
	if !a.detailFocus || a.tab != checksTab {
		return failures
	}
	workflow, _, count := a.currentWorkflow()
	if count == 0 {
		return failures
	}
	selected := failures[:0]
	for _, failure := range failures {
		check := failure.Check
		if check.RunID == workflow.RunID && (workflow.RunID != 0 || check.Workflow == workflow.Name) {
			selected = append(selected, failure)
		}
	}
	return selected
}
