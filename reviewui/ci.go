package reviewui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

const minCIInterval = 15 * time.Second
const maxCIReportChecks = 25
const ciDeliveryTimeout = 75 * time.Second // Herdr may hold delivery for an unfinished draft.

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
	if opts.WatchCI > 0 && opts.Agent == "" {
		return errors.New("--watch-ci requires --agent")
	}
	if opts.Agent != "" && opts.View.Source != "github" {
		return errors.New("--agent requires a GitHub view")
	}
	return nil
}

type deliveryResult struct {
	agent string
	err   error
}

type ciDelivery struct {
	seen     map[string]struct{}
	baseline bool
}

func (d *ciDelivery) remember(failures []review.CIFailure) {
	if d.seen == nil {
		d.seen = make(map[string]struct{})
	}
	for _, failure := range failures {
		d.seen[deliveryID(failure)] = struct{}{}
	}
}

func (d *ciDelivery) newlyFailed(prs []review.PR) []review.CIFailure {
	failures := review.CIFailures(prs)
	if !d.baseline {
		d.remember(failures)
		d.baseline = true
		return nil
	}
	pending := failures[:0]
	for _, failure := range failures {
		if _, already := d.seen[deliveryID(failure)]; !already {
			pending = append(pending, failure)
		}
	}
	return pending
}

func (a *app) selectedFailures() []review.CIFailure {
	if a.jobLog != nil {
		data, loaded := a.pages[a.jobLog.key()]
		if !loaded || data.err != nil {
			return nil
		}
		target := a.jobLog.target()
		target.FailedStep = data.log.FailedStep
		return []review.CIFailure{target}
	}
	pr, ok := a.selectedPR()
	if !ok {
		return nil
	}
	failures := review.CIFailures([]review.PR{pr})
	if a.tab != checksTab {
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
	a.status = message{}
	if a.Agent == "" {
		a.ciStatus = message{"起動時に --agent で宛先を指定", "Set --agent when starting the TUI"}
		return
	}
	if a.jobLog == nil && a.tab == checksTab && a.runReplaced {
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
