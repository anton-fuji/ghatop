package notification

import (
	"context"
	"errors"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

const deliveryTimeout = 75 * time.Second // Herdr may hold delivery for an unfinished draft.

type Result struct {
	Agent string
	Err   error
}

type Report struct {
	Failures []review.CIFailure
	PR       int
	Count    int
	Manual   bool
	Status   Status
}

func (e *Engine) Dispatch(ctx context.Context, prs []review.PR, results chan<- Result) (string, []Skip) {
	return e.dispatch(ctx, prs, results, e.send)
}

func (e *Engine) send(ctx context.Context, t task) error {
	if e.command != "" {
		return review.SendCommandFailures(ctx, e.command, e.repo, t.failures)
	}
	if e.agent == "auto" {
		return review.SendRoutedFailures(ctx, t.agent, e.repo, t.pr, t.failures)
	}
	return review.SendCIFailures(ctx, t.agent, e.repo, t.failures)
}

func (e *Engine) dispatch(ctx context.Context, prs []review.PR, results chan<- Result, send func(context.Context, task) error) (string, []Skip) {
	ready, skipped := e.take(prs)
	// Commit in-flight markers before any external send can start.
	if !e.checkpoint() {
		return "", skipped
	}
	var last string
	for _, t := range ready {
		last = t.agent
		go func() {
			req, cancel := context.WithTimeout(ctx, deliveryTimeout)
			defer cancel()
			err := send(req, t)
			select {
			case results <- Result{Agent: t.agent, Err: err}:
			case <-ctx.Done():
			}
		}()
	}
	return last, skipped
}

func (e *Engine) Finish(result Result) (Report, bool) {
	b, ok := e.active[result.Agent]
	if !ok {
		return Report{}, false
	}
	delete(e.active, result.Agent)
	status := delivered
	switch {
	case errors.Is(result.Err, review.ErrAgentChanged):
		status = unverified
	case errors.Is(result.Err, review.ErrAgentBusy):
		status = busy
		// Only manual retries retain their batch. Automatic retries are
		// recreated from fresh observations.
		if b.manual {
			e.retry = append(e.retry, b)
		}
	case errors.Is(result.Err, review.ErrDeliveryUnknown):
		e.remember(b.failures)
		status = unconfirmed
	case result.Err != nil:
		status = deliveryError
	default:
		e.remember(b.failures)
	}
	// A late receipt still counts for deduplication, but must not overwrite
	// a newer commit, destination or recovery observed while sending.
	h := e.history[b.number]
	if e.agent == "auto" && h.Agent == b.agent && h.SHA == b.failures[0].HeadOID && !h.Recovered {
		h.Status = status
		e.history[b.number] = h
	}
	return Report{Failures: b.failures, PR: b.number, Count: len(b.failures), Manual: b.manual, Status: status}, true
}
