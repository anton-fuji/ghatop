package notification

import (
	"slices"

	"github.com/anton-fuji/ghatop/review"
)

const (
	MaxParallel = 4
	maxChecks   = 25
)

// A refresh must never move queued work to a different Codex session.
type batch struct {
	number   int
	agent    string
	failures []review.CIFailure
	manual   bool
}

type SkipReason uint8

const (
	NoAgent SkipReason = iota + 1
	PinnedElsewhere
	DestinationChanged
	PRChanged
	ChecksChanged
)

type Skip struct {
	Reason SkipReason
	PR     int
}

func (e *Engine) destination(pr int) string {
	if e.agent == "auto" {
		return e.agents[pr]
	}
	return e.agent
}

func (e *Engine) HasRetry() bool { return len(e.retry) > 0 }

func (e *Engine) Retry() {
	e.queue = append(e.queue, e.retry...)
	e.retry = nil
}

// Index occurrences across all recipients. A recipient change cannot start
// a second send while the first is outstanding.
func (e *Engine) queuedIDs() map[string]bool {
	queued := make(map[string]bool)
	remember := func(b batch) {
		for _, f := range b.failures {
			queued[deliveryID(f)] = true
		}
	}
	for _, b := range e.active {
		remember(b)
	}
	for _, b := range e.queue {
		remember(b)
	}
	for _, b := range e.retry {
		remember(b)
	}
	return queued
}

// Queue groups reports by PR, returning the highest-priority skipped PR.
func (e *Engine) Queue(failures []review.CIFailure, manual bool) (skip Skip) {
	if len(failures) == 0 || e.discoveryFailed {
		return
	}
	queued := e.queuedIDs()
	byPR := make(map[int]int)
	for _, f := range failures {
		// Repository logs are immutable, single job snapshots. Never infer a
		// worktree or deliver them through automatic PR monitoring.
		if f.PRNumber == 0 && (!manual || e.agent == "auto" || len(failures) != 1 ||
			f.Check.RunID <= 0 || f.Check.JobID <= 0 || !f.Check.ReportableFailure()) {
			return Skip{NoAgent, 0}
		}
		id := deliveryID(f)
		if queued[id] {
			continue
		}
		agent := e.destination(f.PRNumber)
		if e.agent == "auto" {
			if recipient, ok := e.pinned[id]; !manual && ok && recipient != agent {
				skip = Skip{PinnedElsewhere, f.PRNumber}
				continue
			}
			if agent != "" {
				if e.pinned == nil {
					e.pinned = make(map[string]string)
				}
				e.pinned[id] = agent
			}
		}
		if agent == "" {
			if skip.Reason != PinnedElsewhere {
				skip = Skip{NoAgent, f.PRNumber}
			}
			continue
		}
		queued[id] = true
		i, found := byPR[f.PRNumber]
		if !found || len(e.queue[i].failures) >= maxChecks {
			i = len(e.queue)
			byPR[f.PRNumber] = i
			e.queue = append(e.queue, batch{number: f.PRNumber, agent: agent, manual: manual})
		}
		e.queue[i].failures = append(e.queue[i].failures, f)
	}
	return
}

type task struct {
	batch
	pr review.PR
}

// Recheck queued jobs against the latest PR snapshot, including reruns that
// replace a job without changing the commit. Keep any still-failing siblings.
func (e *Engine) validate(b *batch, prs []review.PR) (review.PR, SkipReason) {
	if e.destination(b.number) != b.agent {
		return review.PR{}, DestinationChanged
	}
	if b.number == 0 {
		// Explicit repository logs were already verified at the job endpoint.
		return review.PR{}, 0
	}
	i := slices.IndexFunc(prs, func(pr review.PR) bool { return pr.Number == b.number })
	if i < 0 || prs[i].HeadOID != b.failures[0].HeadOID {
		return review.PR{}, PRChanged
	}
	pr := prs[i]
	live := review.CIFailures([]review.PR{pr})
	b.failures = slices.DeleteFunc(b.failures, func(f review.CIFailure) bool {
		return !slices.ContainsFunc(live, func(current review.CIFailure) bool { return current.Check == f.Check })
	})
	if len(b.failures) == 0 {
		// An automatic route can still show the previous busy receipt when a
		// rerun is pending or has a different failing job. Preserve recovery.
		if h := e.history[b.number]; b.manual && h.Agent == b.agent && h.SHA == pr.HeadOID && h.Status == busy {
			h.Status = rerun
			e.history[b.number] = h
		}
		return pr, ChecksChanged
	}
	return pr, 0
}

// Skip blocked destinations to fill free slots while preserving per-agent FIFO.
func (e *Engine) take(prs []review.PR) (ready []task, skipped []Skip) {
	if e.discoveryFailed {
		return
	}
	if e.active == nil {
		e.active = make(map[string]batch)
	}
	// A refresh can invalidate a busy manual delivery before the retry tick.
	// Remove stale work now without advancing the retry time for valid jobs.
	waiting := e.retry[:0]
	for _, b := range e.retry {
		if _, reason := e.validate(&b, prs); reason != 0 {
			skipped = append(skipped, Skip{reason, b.number})
			continue
		}
		waiting = append(waiting, b)
	}
	clear(e.retry[len(waiting):])
	e.retry = waiting
	pending := e.queue[:0]
	for _, b := range e.queue {
		if _, busy := e.active[b.agent]; busy || len(e.active) >= MaxParallel {
			pending = append(pending, b)
			continue
		}
		pr, reason := e.validate(&b, prs)
		if reason != 0 {
			if b.manual || reason != ChecksChanged {
				skipped = append(skipped, Skip{reason, b.number})
			}
			continue
		}
		if e.agent == "auto" {
			// Start tracking before the send: CI may recover while hc is busy.
			if e.history == nil {
				e.history = make(map[int]savedRoute)
			}
			e.history[b.number] = savedRoute{Agent: b.agent, SHA: pr.HeadOID}
		}
		e.active[b.agent] = b
		ready = append(ready, task{b, pr})
	}
	clear(e.queue[len(pending):])
	e.queue = pending
	return
}
