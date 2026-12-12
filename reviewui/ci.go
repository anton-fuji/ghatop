package reviewui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

const minCIInterval = 15 * time.Second
const maxCIReportChecks = 25
const ciDeliveryTimeout = 75 * time.Second // Herdr may hold delivery for an unfinished draft.

func (opts Options) validateCI() error {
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
	failures []review.CIFailure
	manual   bool
	err      error
}

type ciDelivery struct {
	seen     map[string]struct{}
	baseline bool
	inFlight bool
	manual   []review.CIFailure
}

func (d *ciDelivery) remember(failures []review.CIFailure) {
	if d.seen == nil {
		d.seen = make(map[string]struct{})
	}
	for _, failure := range failures {
		d.seen[failure.Key()] = struct{}{}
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
		if _, already := d.seen[failure.Key()]; !already {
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

func (a *app) sendFailures(ctx context.Context, failures []review.CIFailure, manual bool, results chan<- deliveryResult) {
	if len(failures) == 0 || a.delivery.inFlight {
		return
	}
	a.delivery.inFlight = true
	agent, repo := a.Agent, a.View.Repo
	a.status = message{}
	a.ciStatus = message{"CI失敗を送信中 · " + agent, "Sending CI failures · " + agent}
	go func() {
		requestCtx, stop := context.WithTimeout(ctx, ciDeliveryTimeout)
		defer stop()
		err := review.SendCIFailures(requestCtx, agent, repo, failures)
		select {
		case results <- deliveryResult{failures, manual, err}:
		case <-ctx.Done():
		}
	}()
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
	a.delivery.queueManual(failures)
	if a.delivery.inFlight {
		a.ciStatus = message{"CI共有を順番待ちに追加", "CI delivery queued"}
	}
	a.sendManual(ctx, results)
}

func (d *ciDelivery) queueManual(failures []review.CIFailure) {
	for _, failure := range failures {
		index := slices.IndexFunc(d.manual, func(queued review.CIFailure) bool {
			return queued.Key() == failure.Key()
		})
		if index < 0 {
			d.manual = append(d.manual, failure)
		} else if failure.FailedStep != "" {
			d.manual[index].FailedStep = failure.FailedStep
		}
	}
}

func (a *app) sendManual(ctx context.Context, results chan<- deliveryResult) {
	if a.delivery.inFlight || len(a.delivery.manual) == 0 {
		return
	}
	count := min(len(a.delivery.manual), maxCIReportChecks)
	failures := slices.Clone(a.delivery.manual[:count])
	a.delivery.manual = a.delivery.manual[count:]
	a.sendFailures(ctx, failures, true, results)
}

func (a *app) invalidateChangedPages(next []review.PR, pending pageKey) bool {
	previous := make(map[int]review.PR, len(a.prs))
	for _, pr := range a.prs {
		previous[pr.Number] = pr
	}
	stable := make(map[int]bool, len(next))
	for _, pr := range next {
		old, found := previous[pr.Number]
		stable[pr.Number] = found && pr.UpdatedAt.Equal(old.UpdatedAt) &&
			pr.HeadOID == old.HeadOID && slices.Equal(pr.Checks, old.Checks)
	}
	for key := range a.pages {
		if key.tab != jobLogTab && !stable[key.pr] {
			delete(a.pages, key)
		}
	}
	return pending.tab != jobLogTab && pending.pr != 0 && !stable[pending.pr]
}

func (a *app) finishCI(result deliveryResult) {
	a.delivery.inFlight = false
	if errors.Is(result.err, review.ErrDeliveryUnknown) {
		a.delivery.remember(result.failures)
		a.delivery.removeManual(result.failures)
		a.ciStatus = message{"CI共有を確認できません · 必要なら手動再送", "CI delivery unconfirmed · resend manually if needed"}
		return
	}
	if errors.Is(result.err, review.ErrAgentBusy) {
		if result.manual {
			a.delivery.queueManual(result.failures)
			a.ciStatus = message{"宛先が作業中 · 共有を順番待ち", "Agent busy · delivery queued"}
		} else {
			a.ciStatus = message{"宛先が作業中 · 次の更新で再試行", "Agent busy · retry at next refresh"}
		}
		return
	}
	if result.err != nil {
		detail := strings.ReplaceAll(result.err.Error(), "\n", " ")
		a.ciStatus = message{"CI共有エラー · " + detail, "CI delivery failed · " + detail}
		return
	}
	a.delivery.remember(result.failures)
	a.delivery.removeManual(result.failures)
	count := len(result.failures)
	en := fmt.Sprintf("Sent %d failed checks · %s", count, a.Agent)
	if count == 1 {
		en = "Sent 1 failed check · " + a.Agent
	}
	a.ciStatus = message{
		fmt.Sprintf("失敗 %d 件を共有 · %s", count, a.Agent),
		en,
	}
}

func (d *ciDelivery) removeManual(failures []review.CIFailure) {
	d.manual = slices.DeleteFunc(d.manual, func(queued review.CIFailure) bool {
		return slices.ContainsFunc(failures, func(sent review.CIFailure) bool {
			return queued.Key() == sent.Key()
		})
	})
}
