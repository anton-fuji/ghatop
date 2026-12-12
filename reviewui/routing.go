package reviewui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
)

// The queue pins the PR, commit, failure and recipient together. A refresh
// must never move queued work to a different Codex session.
type routedBatch struct {
	number   int
	agent    string
	failures []review.CIFailure
	manual   bool
}

type routeHistory struct {
	agent, sha string
	status     message
	recovered  bool
}

type routingState struct {
	discoveryFailed bool
	recovered       []string
	agents          map[int]string
	pinned          map[string]string
	history         map[int]routeHistory
	queue           []routedBatch
	retry           []routedBatch
	active          map[string]routedBatch
}

func (a *app) routeLabel(pr review.PR) string {
	agent := a.routing.agents[pr.Number]
	if agent == "" {
		return a.tr("宛先未確定", "No unique agent")
	}
	label := "Codex " + agent
	if h, ok := a.routing.history[pr.Number]; ok && h.agent == agent {
		label += " · " + h.status.text(a.View.Locale)
	}
	return label
}

func (a *app) updateRoutes(result fetchResult) {
	r := &a.routing
	r.agents = result.agents
	r.discoveryFailed = result.routeErr != nil
	r.recovered = nil
	if r.pinned == nil {
		r.pinned = make(map[string]string)
	}
	if r.history == nil {
		r.history = make(map[int]routeHistory)
	}
	if result.routeErr != nil {
		a.ciStatus = message{"宛先を取得できません · " + result.routeErr.Error(), "Agent discovery failed · " + result.routeErr.Error()}
	} else {
		a.ciStatus = message{fmt.Sprintf("担当確定 %d/%d", len(r.agents), len(a.prs)), fmt.Sprintf("Agents matched %d/%d", len(r.agents), len(a.prs))}
	}
	for _, pr := range a.prs {
		h, exists := r.history[pr.Number]
		if !exists {
			continue
		}
		if pr.State() == review.Passing && !h.recovered {
			h.recovered = true
			h.status = message{"CI復旧", "Recovered"}
			r.recovered = append(r.recovered, fmt.Sprintf("#%d", pr.Number))
		} else if pr.State() != review.Passing && (pr.HeadOID != h.sha || h.recovered) {
			h.recovered = false
			h.status = message{"新しいコミット", "New commit"}
			if pr.HeadOID == h.sha {
				h.status = message{"CI再実行", "CI rerun"}
			}
		}
		r.history[pr.Number] = h
	}
}

func (a *app) queueRoutes(failures []review.CIFailure, manual bool) {
	if len(failures) == 0 || a.routing.discoveryFailed {
		return
	}
	r := &a.routing
	// Index by occurrence across all recipients. In particular, a changed
	// recipient cannot start a second send while the first is outstanding.
	queued := make(map[string]bool)
	remember := func(b routedBatch) {
		for _, f := range b.failures {
			queued[deliveryID(f)] = true
		}
	}
	for _, b := range r.active {
		remember(b)
	}
	for _, b := range r.queue {
		remember(b)
	}
	for _, b := range r.retry {
		remember(b)
	}
	byPR := make(map[int]int)
	var unmatched, changed int
	for _, f := range failures {
		id := deliveryID(f)
		if queued[id] {
			continue
		}
		agent := a.Agent
		if agent == "auto" {
			agent = r.agents[f.PRNumber]
			if recipient, ok := r.pinned[id]; !manual && ok && recipient != agent {
				changed = f.PRNumber
				continue
			}
			if agent != "" {
				r.pinned[id] = agent
			}
		}
		if agent == "" {
			unmatched = f.PRNumber
			continue
		}
		queued[id] = true
		i, found := byPR[f.PRNumber]
		if !found || len(r.queue[i].failures) >= maxCIReportChecks {
			i = len(r.queue)
			byPR[f.PRNumber] = i
			r.queue = append(r.queue, routedBatch{number: f.PRNumber, agent: agent, manual: manual})
		}
		r.queue[i].failures = append(r.queue[i].failures, f)
	}
	if changed != 0 {
		a.ciStatus = message{fmt.Sprintf("#%d 宛先変更 · 手動で再確認", changed), fmt.Sprintf("#%d Destination changed · check before sending", changed)}
	} else if unmatched != 0 {
		a.ciStatus = message{fmt.Sprintf("#%d 宛先未確定 · 未送信", unmatched), fmt.Sprintf("#%d No unique agent · not sent", unmatched)}
	}
}

const maxParallelRoutes = 4

type routeTask struct {
	routedBatch
	pr review.PR
}

// Each destination has at most one outstanding hc send. Skip blocked
// destinations when filling the free slots, preserving per-agent FIFO.
func (a *app) takeRoutes() []routeTask {
	r := &a.routing
	if r.discoveryFailed {
		return nil
	}
	if r.active == nil {
		r.active = make(map[string]routedBatch)
	}
	pending := r.queue[:0]
	var ready []routeTask
	for _, b := range r.queue {
		if _, busy := r.active[b.agent]; busy || len(r.active) >= maxParallelRoutes {
			pending = append(pending, b)
			continue
		}
		if a.Agent == "auto" && r.agents[b.number] != b.agent {
			a.ciStatus = message{"宛先変更 · 未送信", "Destination changed · not sent"}
			continue
		}
		i := slices.IndexFunc(a.prs, func(pr review.PR) bool { return pr.Number == b.number })
		if i < 0 || a.prs[i].HeadOID != b.failures[0].HeadOID {
			a.ciStatus = message{"PR変更 · 未送信", "PR changed · not sent"}
			continue
		}
		pr := a.prs[i]
		live := review.CIFailures([]review.PR{pr})
		b.failures = slices.DeleteFunc(b.failures, func(f review.CIFailure) bool {
			return !slices.ContainsFunc(live, func(current review.CIFailure) bool { return current.Check == f.Check })
		})
		if len(b.failures) == 0 {
			continue
		}
		r.active[b.agent] = b
		ready = append(ready, routeTask{b, pr})
	}
	r.queue = pending
	return ready
}

func (a *app) dispatchRoute(ctx context.Context, results chan<- deliveryResult) {
	ready := a.takeRoutes()
	// Commit the in-flight markers before any external send can start.
	if !a.checkpointCI() {
		return
	}
	repo, auto := a.View.Repo, a.Agent == "auto"
	for _, b := range ready {
		a.ciStatus = message{"送信中 · " + b.agent, "Sending · " + b.agent}
		go func() {
			req, cancel := context.WithTimeout(ctx, ciDeliveryTimeout)
			defer cancel()
			var err error
			if auto {
				err = review.SendRoutedFailures(req, b.agent, repo, b.pr, b.failures)
			} else {
				err = review.SendCIFailures(req, b.agent, repo, b.failures)
			}
			select {
			case results <- deliveryResult{agent: b.agent, err: err}:
			case <-ctx.Done():
			}
		}()
	}
}

func (a *app) finishRoute(result deliveryResult) {
	r := &a.routing
	b, ok := r.active[result.agent]
	if !ok {
		return
	}
	delete(r.active, result.agent)
	status := message{"共有済み", "Delivered"}
	switch {
	case errors.Is(result.err, review.ErrAgentChanged):
		status = message{"作業場所を確認できず未送信", "Worktree unverified · not sent"}
	case errors.Is(result.err, review.ErrAgentBusy):
		status = message{"作業中 · 再試行待ち", "Busy · retry pending"}
		// Automatic retries use fresh observations. Manual retries keep the
		// original destination until the next manual timer tick.
		if b.manual {
			r.retry = append(r.retry, b)
		}
	case errors.Is(result.err, review.ErrDeliveryUnknown):
		a.delivery.remember(b.failures)
		status = message{"送信未確認", "Unconfirmed"}
	case result.err != nil:
		status = message{"送信エラー", "Delivery error"}
	default:
		a.delivery.remember(b.failures)
	}
	if a.Agent != "auto" {
		count := len(b.failures)
		if result.err == nil {
			status = message{fmt.Sprintf("失敗 %d 件を共有", count), fmt.Sprintf("Sent %d failed checks", count)}
			if count == 1 {
				status.en = "Sent 1 failed check"
			}
		} else if errors.Is(result.err, review.ErrAgentBusy) && b.manual {
			status = message{"宛先が作業中 · 共有を順番待ち", "Agent busy · delivery queued"}
		} else if errors.Is(result.err, review.ErrDeliveryUnknown) {
			status = message{"CI共有を確認できません · 必要なら手動再送", "CI delivery unconfirmed · resend manually if needed"}
		}
		a.ciStatus = message{status.ja + " · " + b.agent, status.en + " · " + b.agent}
		return
	}
	r.history[b.number] = routeHistory{agent: b.agent, sha: b.failures[0].HeadOID, status: status}
	label := fmt.Sprintf("#%d · %s · ", b.number, b.agent)
	a.ciStatus = message{label + status.ja, label + status.en}
}

func (a *app) deliveryNotice() string {
	status := a.ciStatus.text(a.View.Locale)
	if len(a.routing.recovered) == 0 {
		return status
	}
	recovered := strings.Join(a.routing.recovered, ", ") + a.tr(" CI復旧", " CI recovered")
	if status != "" {
		recovered += " · " + status
	}
	return recovered
}
