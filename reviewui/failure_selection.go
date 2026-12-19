package reviewui

import "github.com/anton-fuji/ghatop/review"

// The clipboard preview and manual delivery must respect the same selection.
// An open log stays pinned to its job even when the Checks list changes.
func (a *app) failureSelectionIssue() message {
	if v := a.jobLog; v != nil && v.repository {
		c := v.target().Check
		if c.RunID <= 0 || c.JobID <= 0 || !c.ReportableFailure() {
			return message{"失敗したジョブを選択", "Select a failed job"}
		}
		return message{}
	}
	if a.prReplaced {
		return message{"PRを選び直してください", "Select a PR again"}
	}
	if a.jobLog == nil && a.detailFocus && a.tab == checksTab && a.runReplaced {
		key := a.paletteShortcut('4')
		return message{"実行が変わりました · " + key + " または [ ] で選び直す", "Workflow changed · select it again with " + key + " or [ ]"}
	}
	return message{}
}

func (a *app) selectedFailures() []review.CIFailure {
	if a.failureSelectionIssue() != (message{}) {
		return nil
	}
	if a.jobLog != nil {
		data, loaded := a.pages[a.jobLog.key()]
		if !loaded || data.err != nil {
			return nil
		}
		target := a.jobLog.target()
		if a.jobLog.repository {
			link, _ := a.currentLink()
			target.Check.URL = link.url
		}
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
