// Package notification schedules CI failure reports independently of terminal state.
// The caller owns the event loop. Only sends run concurrently, returning one Result
// per completed batch for the caller to pass to Finish.
package notification

import (
	"crypto/sha256"
	"fmt"

	"github.com/anton-fuji/ghatop/review"
)

type Engine struct {
	repo, agent     string
	command         string
	store           *stateFile
	seen            map[string]struct{}
	baseline        bool
	agents          map[int]string
	discoveryFailed bool
	pinned          map[string]string
	history         map[int]savedRoute
	queue, retry    []batch
	active          map[string]batch
}

func deliveryID(f review.CIFailure) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(f.HeadOID+"\x00"+f.Key())))
}

func (e *Engine) remember(failures []review.CIFailure) {
	if e.seen == nil {
		e.seen = make(map[string]struct{})
	}
	for _, failure := range failures {
		e.seen[deliveryID(failure)] = struct{}{}
	}
}

// NewlyFailed records the initial baseline but leaves subsequent failures
// eligible for retry until delivery is successful or unconfirmed.
func (e *Engine) NewlyFailed(prs []review.PR) []review.CIFailure {
	failures := review.CIFailures(prs)
	if !e.baseline {
		e.remember(failures)
		e.baseline = true
		return nil
	}
	pending := failures[:0]
	for _, failure := range failures {
		if _, already := e.seen[deliveryID(failure)]; !already {
			pending = append(pending, failure)
		}
	}
	return pending
}

func (e *Engine) Route(number int) (string, Status) {
	agent := e.agents[number]
	if h, ok := e.history[number]; ok && h.Agent == agent {
		return agent, h.Status
	}
	return agent, Status{}
}

// UpdateRoutes returns PR numbers whose CI just recovered.
func (e *Engine) UpdateRoutes(prs []review.PR, agents map[int]string, discoveryErr error) []int {
	e.agents = agents
	e.discoveryFailed = discoveryErr != nil
	var recovered []int
	for _, pr := range prs {
		h, exists := e.history[pr.Number]
		if !exists {
			continue
		}
		// A pending rerun or commit can finish green without ever failing.
		// Only observing another failure arms the next recovery notice.
		state := pr.State()
		switch {
		case state == review.Passing && !h.Recovered:
			h.Recovered = true
			h.Status = recoveredStatus
			recovered = append(recovered, pr.Number)
		case state == review.Passing:
			if h.Status == newCommit || h.Status == rerun {
				h.Status = Status{}
			}
		default:
			if pr.HeadOID != h.SHA {
				h.Status = newCommit
			} else if h.Recovered {
				h.Status = rerun
			}
			if state == review.Failing {
				h.Recovered = false
			}
		}
		h.SHA = pr.HeadOID
		e.history[pr.Number] = h
	}
	return recovered
}
