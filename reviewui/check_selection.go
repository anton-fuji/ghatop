package reviewui

import (
	"slices"

	"github.com/anton-fuji/ghatop/review"
)

type checkState struct {
	workflowIndex  int
	workflowChosen bool
	runReplaced    bool
	checkChoice    string
	revealCheck    bool
	checksTop      int
	graphTop       int
	historyTop     int
	replay         replayState
}

// Pick once, before the first visit. Subsequent visits respect manual selection
// and refresh keeps tracking the same run even after it turns green.
func (a *app) chooseInitialWorkflow() {
	if a.workflowChosen || a.runReplaced {
		return
	}
	pr, _ := a.selectedPR()
	runs := pr.WorkflowRuns()
	if len(runs) == 0 {
		return
	}
	a.workflowChosen = true
	for i, run := range runs {
		if slices.ContainsFunc(run.Jobs, func(j review.Job) bool { return j.State == review.Failing }) {
			a.workflowIndex = i
			return
		}
	}
}

func (a *app) retainWorkflow(previous review.Workflow) {
	pr, _ := a.selectedPR()
	for index, workflow := range pr.WorkflowRuns() {
		if previous.RunID == workflow.RunID && (previous.RunID != 0 || previous.Name == workflow.Name) {
			a.workflowIndex = index
			return
		}
	}
	a.checkState = checkState{workflowChosen: a.workflowChosen, runReplaced: true}
}

func (a *app) cycleWorkflow(key rune) {
	_, index, count := a.currentWorkflow()
	switch count {
	case 0:
		return
	case 1:
		a.workflowChosen = true
		a.runReplaced = false
		return
	}
	step := 1
	if key == '[' {
		step = -1
	}
	a.local = detailSearch{}
	a.checkState = checkState{
		workflowChosen: true,
		workflowIndex:  (index + step + count) % count,
	}
}

func (a *app) canOpenJobLog() bool {
	return a.detailFocus && a.tab == checksTab && (a.checkView == summaryPane || a.checkView == graphPane)
}

func (a *app) hasCheckJobs() bool {
	workflow, _, _, _, _ := a.displayWorkflow()
	if a.local.query != "" {
		return a.chosenCheckID(workflow) != ""
	}
	return len(a.checkJobs(workflow)) > 0
}

type checkJob struct {
	id       string
	failures []review.CIFailure
}

func (a *app) checkJobs(workflow review.Workflow) []checkJob {
	if a.runReplaced || (a.View.Source != "github" && !a.View.IsDemo()) {
		return nil
	}
	pr, ok := a.selectedPR()
	if !ok {
		return nil
	}
	var jobs []checkJob
	for _, job := range workflow.Jobs {
		pr.Checks = job.Checks
		failures := review.CIFailures([]review.PR{pr})
		if a.View.Source == "github" {
			failures = slices.DeleteFunc(failures, func(f review.CIFailure) bool {
				return f.Check.RunID <= 0 || f.Check.JobID <= 0
			})
		}
		if len(failures) > 0 {
			jobs = append(jobs, checkJob{id: job.ID, failures: failures})
		}
	}
	return jobs
}

func (a *app) chosenCheckJob(jobs []checkJob) (int, int) {
	choice := a.checkChoice
	if a.local.query != "" && a.canOpenJobLog() && a.jobLog == nil {
		choice = a.local.failure
		if choice == "" || a.local.index < 0 {
			return -1, -1
		}
	}
	if choice != "" {
		for index, job := range jobs {
			if member := slices.IndexFunc(job.failures, func(f review.CIFailure) bool {
				return f.Key() == choice
			}); member >= 0 {
				return index, member
			}
		}
		return -1, -1
	}
	return 0, 0
}

func (a *app) checkChoiceLost() bool {
	if a.checkChoice == "" || a.runReplaced || a.local.query != "" {
		return false
	}
	workflow, _, _, _, _ := a.displayWorkflow()
	index, _ := a.chosenCheckJob(a.checkJobs(workflow))
	return index < 0
}

func (a *app) chosenCheckID(workflow review.Workflow) string {
	jobs := a.checkJobs(workflow)
	if len(jobs) == 0 {
		return ""
	}
	index, _ := a.chosenCheckJob(jobs)
	if index < 0 {
		return ""
	}
	return jobs[index].id
}

func (a *app) moveCheckJob(key rune) {
	workflow, _, _, _, _ := a.displayWorkflow()
	jobs := a.checkJobs(workflow)
	if len(jobs) == 0 {
		return
	}
	index, _ := a.chosenCheckJob(jobs)
	step := 1
	if key == '{' {
		step = -1
		if index < 0 {
			index = 0
		}
	}
	a.local = detailSearch{}
	a.checkChoice = jobs[(index+step+len(jobs))%len(jobs)].failures[0].Key()
	a.revealCheck = true
	a.status = message{}
}

func (a *app) openJobLog() {
	workflow, _, _, _, _ := a.displayWorkflow()
	jobs := a.checkJobs(workflow)
	if len(jobs) == 0 {
		if a.runReplaced {
			return
		}
		if len(workflow.Jobs) > 0 && a.View.Source == "github" {
			a.status = message{"この実行に開ける失敗ログがありません", "No failed job log available for this run"}
		}
		return
	}
	index, member := a.chosenCheckJob(jobs)
	if index < 0 {
		a.status = selectAnotherJob
		if a.local.query != "" {
			a.status = message{"該当する失敗ログなし", "No matching failure log"}
		}
		return
	}
	a.checkChoice = jobs[index].failures[member].Key()
	a.prReplaced = false
	pr, _ := a.selectedPR()
	a.enterLog(jobs[index].failures, member)
	a.jobLog.pr, a.jobLog.workflow = pr, workflow
	a.status = message{}
}
