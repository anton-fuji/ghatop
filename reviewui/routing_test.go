package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func routedApp() *app {
	a := mouseApp()
	a.Agent = "auto"
	a.updateRoutes(fetchResult{agents: map[int]string{1: "t1", 2: "t2"}})
	return a
}

func TestRoutesGroupPerPRAndPinRetry(t *testing.T) {
	a := routedApp()
	a.delivery.newlyFailed(nil)
	pending := a.delivery.newlyFailed(a.prs)
	a.queueRoutes(pending, false)
	a.queueRoutes(pending, false)
	r := &a.routing
	if len(r.queue) != 2 {
		t.Fatalf("expected two matched destinations: %+v", r.queue)
	}
	for _, b := range r.queue {
		if b.agent != r.agents[b.number] || len(b.failures) != 2 {
			t.Fatal("wrong destination or batch size")
		}
		for _, f := range b.failures {
			if f.PRNumber != b.number {
				t.Fatal("cross-PR report")
			}
		}
	}
	r.active = &r.queue[0]
	r.queue = r.queue[1:]
	a.finishRoute(deliveryResult{err: review.ErrAgentBusy})
	r.active = &r.queue[0]
	r.queue = nil
	a.finishRoute(deliveryResult{})
	if !strings.Contains(a.routeLabel(a.prs[1]), "Delivered") {
		t.Fatal("missing delivery state")
	}
	r.agents[1] = "t3"
	a.queueRoutes(a.delivery.newlyFailed(a.prs), false)
	if len(r.queue) != 0 {
		t.Fatal("busy report moved to replacement terminal or repeated a delivery")
	}
	r.agents[1] = "t1"
	a.queueRoutes(a.delivery.newlyFailed(a.prs), false)
	if len(r.queue) != 1 || r.queue[0].number != 1 {
		t.Fatal("did not retry original destination")
	}
	a.prs[1].HeadOID = "new"
	a.updateRoutes(fetchResult{agents: r.agents})
	if !strings.Contains(a.routeLabel(a.prs[1]), "New commit") {
		t.Fatal("push not tracked")
	}
	a.prs[1].Checks = a.prs[1].Checks[2:]
	a.updateRoutes(fetchResult{agents: r.agents})
	if !strings.Contains(a.routeLabel(a.prs[1]), "Recovered") {
		t.Fatal("recovery not tracked")
	}
	a.queueRoutes(review.CIFailures(a.prs[2:]), false)
	if notice := a.deliveryNotice(); !strings.Contains(notice, "#2 CI recovered") || !strings.Contains(notice, "No unique agent") {
		t.Fatal(notice)
	}
}

func TestRoutedManualRetryCannotChangeTarget(t *testing.T) {
	a := routedApp()
	a.queueRoutes(a.selectedFailures(), true)
	r := &a.routing
	r.active = &r.queue[0]
	r.queue = nil
	a.finishRoute(deliveryResult{err: review.ErrAgentBusy})
	if len(r.retry) != 1 {
		t.Fatal("lost manual request")
	}
	r.agents[1] = "t9"
	r.queue, r.retry = r.retry, nil
	a.dispatchRoute(t.Context(), nil)
	if r.active != nil || len(r.queue) > 0 {
		t.Fatal("retried with a different destination")
	}
}

func TestUnconfirmedRoutingNotRepeated(t *testing.T) {
	a := routedApp()
	a.delivery.newlyFailed(nil)
	a.queueRoutes(a.selectedFailures(), false)
	a.routing.active = &a.routing.queue[0]
	a.routing.queue = nil
	a.finishRoute(deliveryResult{err: review.ErrDeliveryUnknown})
	if got := a.delivery.newlyFailed(a.prs[:1]); len(got) != 0 {
		t.Fatal("repeated unconfirmed report")
	}
}
