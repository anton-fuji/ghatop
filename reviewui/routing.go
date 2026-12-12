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
	recovered []string
	agents    map[int]string
	pinned    map[string]string
	history   map[int]routeHistory
	queue     []routedBatch
	retry     []routedBatch
	active    *routedBatch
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
	r := &a.routing
	var unmatched, changed int
	for _, f := range failures {
		agent := r.agents[f.PRNumber]
		if !manual {
			if recipient, ok := r.pinned[f.Key()]; ok && recipient != agent {
				changed = f.PRNumber
				continue
			}
			if agent != "" {
				r.pinned[f.Key()] = agent
			}
		}
		if agent == "" {
			unmatched = f.PRNumber
			continue
		}
		contains := func(b routedBatch) bool {
			return b.number == f.PRNumber && slices.ContainsFunc(b.failures, func(other review.CIFailure) bool { return f.Key() == other.Key() })
		}
		if r.active != nil && contains(*r.active) || slices.ContainsFunc(r.queue, contains) || slices.ContainsFunc(r.retry, contains) {
			continue
		}
		i := slices.IndexFunc(r.queue, func(b routedBatch) bool {
			return b.agent == agent && b.number == f.PRNumber && b.manual == manual && b.failures[0].HeadOID == f.HeadOID && len(b.failures) < maxCIReportChecks
		})
		if i < 0 {
			i = len(r.queue)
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

func (a *app) dispatchRoute(ctx context.Context, results chan<- deliveryResult) {
	r := &a.routing
	if r.active != nil {
		return
	}
	for len(r.queue) > 0 {
		b := r.queue[0]
		r.queue = r.queue[1:]
		i := slices.IndexFunc(a.prs, func(pr review.PR) bool { return pr.Number == b.number })
		if i < 0 || r.agents[b.number] != b.agent || a.prs[i].HeadOID != b.failures[0].HeadOID {
			a.ciStatus = message{"PRまたは宛先変更 · 未送信", "PR or destination changed · not sent"}
			continue
		}
		pr := a.prs[i]
		r.active = &b
		a.ciStatus = message{"送信中 · " + b.agent, "Sending · " + b.agent}
		repo := a.View.Repo
		go func() {
			req, cancel := context.WithTimeout(ctx, ciDeliveryTimeout)
			defer cancel()
			err := review.SendRoutedFailures(req, b.agent, repo, pr, b.failures)
			select {
			case results <- deliveryResult{b.failures, b.manual, err}:
			case <-ctx.Done():
			}
		}()
		return
	}
}

func (a *app) finishRoute(result deliveryResult) {
	r := &a.routing
	b := r.active
	r.active = nil
	status := message{"共有済み", "Delivered"}
	switch {
	case errors.Is(result.err, review.ErrAgentChanged):
		status = message{"作業場所を確認できず未送信", "Worktree unverified · not sent"}
	case errors.Is(result.err, review.ErrAgentBusy):
		status = message{"作業中 · 再試行待ち", "Busy · retry pending"}
		// Automatic retries use fresh observations. Manual retries keep the
		// original destination until the next manual timer tick.
		if b.manual {
			r.retry = append(r.retry, *b)
		}
	case errors.Is(result.err, review.ErrDeliveryUnknown):
		a.delivery.remember(b.failures)
		status = message{"送信未確認", "Unconfirmed"}
	case result.err != nil:
		status = message{"送信エラー", "Delivery error"}
	default:
		a.delivery.remember(b.failures)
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
