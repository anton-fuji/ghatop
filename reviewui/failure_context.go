package reviewui

import (
	"encoding/json"
	"strings"

	"github.com/anton-fuji/ghatop/internal/citrends"
	"github.com/anton-fuji/ghatop/review"
)

type failureSummary struct {
	PR       int    `json:"pr,omitempty"`
	SHA      string `json:"head_sha,omitempty"`
	Workflow string `json:"workflow,omitempty"`
	Job      string `json:"job"`
	Run      int64  `json:"run_id,omitempty"`
	JobID    int64  `json:"job_id,omitempty"`
	Step     string `json:"failed_step,omitempty"`
	Location string `json:"location,omitempty"`
	LastPass int64  `json:"baseline_run_id,omitempty"`
	LastJob  int64  `json:"baseline_job_id,omitempty"`
	History  string `json:"recent_results_oldest_first,omitempty"`
}

// The preview is a snapshot. Never include raw log lines or start a fetch
// merely because the user opened it.
func (a *app) failureSnapshot() string {
	failures := a.selectedFailures()
	if v := a.jobLog; v != nil && v.repository && v.target().Check.State == review.Failing {
		failures = []review.CIFailure{v.target()}
	}
	report := struct {
		Repo     string           `json:"repo"`
		Failures []failureSummary `json:"failures"`
	}{Repo: a.View.Repo}
	for _, f := range failures {
		c := f.Check
		entry := failureSummary{PR: f.PRNumber, SHA: f.HeadOID, Workflow: c.Workflow, Job: c.Name, Run: c.RunID, JobID: c.JobID, Step: f.FailedStep, LastPass: f.BaselineRunID, LastJob: f.BaselineJobID}
		if v := a.jobLog; v != nil {
			if v.original != nil {
				v = v.original
			}
			log := a.pages[v.key()].log
			entry.Step = log.FailedStep
			for _, i := range v.Errors {
				if i >= 0 && i < len(log.Lines) {
					entry.Location = review.JobLogLocation(log.Lines[i])
					if entry.Location != "" {
						break
					}
				}
			}
		}
		if f.PRNumber > 0 {
			base := historyBase(f.PRNumber, review.Workflow{RunID: c.RunID, Name: c.Workflow})
			runs := a.pages[base].history.Runs
			results, baseline := citrends.JobHistory(runs, c.Name, c.RunID)
			var history strings.Builder
			for _, result := range results {
				history.WriteRune(historyMarks[result])
			}
			entry.History = history.String()
			if entry.LastPass == 0 {
				entry.LastPass = baseline
			}
		}
		report.Failures = append(report.Failures, entry)
	}
	if len(report.Failures) == 0 {
		return ""
	}
	data, _ := json.MarshalIndent(report, "", "  ")
	return string(data)
}
