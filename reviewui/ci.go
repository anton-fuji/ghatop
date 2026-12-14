package reviewui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

const minCIInterval = 15 * time.Second

func (opts Options) validateCI() error {
	if opts.RefreshInterval != 0 && opts.RefreshInterval < 5*time.Second {
		return errors.New("--refresh must be 0 or at least 5s")
	}
	if opts.RefreshInterval > 0 && opts.View.Source != "github" {
		return errors.New("--refresh requires a GitHub view")
	}
	if opts.WatchCI < 0 || opts.WatchCI > 0 && opts.WatchCI < minCIInterval {
		return fmt.Errorf("--watch-ci must be at least %s", minCIInterval)
	}
	if opts.AgentCommand != "" && opts.Agent != "" {
		return errors.New("choose either --agent or --agent-command")
	}
	if opts.AgentCommand != "" && opts.View.Source != "github" {
		return errors.New("--agent-command requires a GitHub view")
	}
	if opts.WatchCI > 0 && opts.Agent == "" && opts.AgentCommand == "" {
		return errors.New("--watch-ci requires --agent or --agent-command")
	}
	if opts.Agent != "" && opts.View.Source != "github" {
		return errors.New("--agent requires a GitHub view")
	}
	return nil
}

func (a *app) selectedFailures() []review.CIFailure {
	if a.prReplaced || (a.jobLog != nil && a.jobLog.repository) {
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

func (a *app) manualCI(ctx context.Context, results chan<- deliveryResult) {
	if a.jobLog != nil && a.jobLog.repository {
		a.status = prLogOnly
		return
	}
	a.status = message{}
	if a.Agent == "" {
		a.ciStatus = message{"--agent または --agent-command で起動", "Start with --agent or --agent-command"}
		return
	}
	if a.prReplaced {
		// The persistent re-selection hint is rendered by footerStatus.
		return
	}
	if a.jobLog == nil && a.detailFocus && a.tab == checksTab && a.runReplaced {
		a.ciStatus = message{"実行が変わりました · 4 または [ ] で選び直す", "Workflow changed · select it again with 4 or [ ]"}
		return
	}
	failures := a.selectedFailures()
	if len(failures) == 0 {
		if a.jobLog != nil {
			a.ciStatus = message{"ジョブを確認してから共有できます", "Wait for the job log or retry before sharing"}
			return
		}
		a.ciStatus = message{"選択中に失敗ジョブがありません", "No failed jobs in the selection"}
		return
	}
	a.queueRoutes(failures, true)
	a.dispatchRoute(ctx, results)
}
