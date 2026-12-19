package notification

import (
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

type watcher struct {
	Engine
	prs []review.PR
}

func fixture() *watcher {
	a := &watcher{}
	a.agent = "auto"
	for i := 1; i <= 4; i++ {
		a.prs = append(a.prs, review.PR{Number: i, Checks: []review.Check{
			{Name: "test", State: review.Failing, JobID: 1, RunID: 11},
			{Name: "lint", State: review.Failing, JobID: 2, RunID: 11},
			{Name: "pass", State: review.Passing, JobID: 3, RunID: 11},
		}})
	}
	a.UpdateRoutes(a.prs, map[int]string{1: "t1", 2: "t2"}, nil)
	return a
}

func (a *watcher) takeRoutes() []task {
	tasks, _ := a.take(a.prs)
	return tasks
}

func TestRoutesGroupPerPRAndPinRetry(t *testing.T) {
	a := fixture()
	a.NewlyFailed(nil)
	pending := a.NewlyFailed(a.prs)
	a.Queue(pending, false)
	a.Queue(pending, false)
	r := &a.Engine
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
	a.takeRoutes()
	a.Finish(Result{Agent: "t1", Err: review.ErrAgentBusy})
	a.Finish(Result{Agent: "t2"})
	if a.history[2].Status != delivered {
		t.Fatal("missing delivery state")
	}
	r.agents[1] = "t3"
	a.Queue(a.NewlyFailed(a.prs), false)
	if len(r.queue) != 0 {
		t.Fatal("busy report moved to replacement terminal or repeated a delivery")
	}
	r.agents[1] = "t1"
	a.Queue(a.NewlyFailed(a.prs), false)
	if len(r.queue) != 1 || r.queue[0].number != 1 {
		t.Fatal("did not retry original destination")
	}
	a.prs[1].HeadOID = "new"
	a.UpdateRoutes(a.prs, r.agents, nil)
	if a.history[2].Status != newCommit {
		t.Fatal("push not tracked")
	}
	a.prs[1].Checks = a.prs[1].Checks[2:]
	a.UpdateRoutes(a.prs, r.agents, nil)
	if a.history[2].Status != recoveredStatus {
		t.Fatal("recovery not tracked")
	}
	if got := a.Queue(review.CIFailures(a.prs[2:]), false); got.Reason != NoAgent {
		t.Fatal(got)
	}
}

func TestRoutedManualRetryCannotChangeTarget(t *testing.T) {
	a := fixture()
	a.Queue(review.CIFailures(a.prs[:1]), true)
	r := &a.Engine
	a.takeRoutes()
	a.Finish(Result{Agent: "t1", Err: review.ErrAgentBusy})
	if len(r.retry) != 1 {
		t.Fatal("lost manual request")
	}
	r.agents[1] = "t9"
	a.Retry()
	a.takeRoutes()
	if len(r.active) > 0 || len(r.queue) > 0 {
		t.Fatal("retried with a different destination")
	}
}

func TestRerunCancelsOnlySupersededManualFailures(t *testing.T) {
	for _, state := range []review.Filter{review.Passing, review.Pending, review.Failing} {
		t.Run(string(state), func(t *testing.T) {
			a := fixture()
			a.Queue(review.CIFailures(a.prs[:2]), true)
			a.takeRoutes()
			for _, agent := range []string{"t1", "t2"} {
				a.Finish(Result{Agent: agent, Err: review.ErrAgentBusy})
			}
			a.prs[0].Checks = []review.Check{{Name: "test", RunID: 11, JobID: 9, State: state}}
			a.prs[1].Checks[0].State = review.Passing
			a.UpdateRoutes(a.prs, a.agents, nil)
			// Refresh removes stale jobs without sending before the retry tick.
			tasks, skip := a.take(a.prs)
			if len(tasks) != 0 || len(skip) != 1 || skip[0] != (Skip{ChecksChanged, 1}) || len(a.retry) != 1 {
				t.Fatalf("tasks %v, skip %v, retries %v", tasks, skip, a.retry)
			}
			want := rerun
			if state == review.Passing {
				want = recoveredStatus
			}
			if _, status := a.Route(1); status != want {
				t.Fatalf("route status %v, want %v", status, want)
			}
			a.Retry()
			tasks, skip = a.take(a.prs)
			if len(skip) != 0 || len(tasks) != 1 || tasks[0].agent != "t2" || len(tasks[0].failures) != 1 || tasks[0].failures[0].Check.JobID != 2 {
				t.Fatalf("wrong remaining delivery %v, skip %v", tasks, skip)
			}
		})
	}
}

func TestUnconfirmedRoutingNotRepeated(t *testing.T) {
	a := fixture()
	a.NewlyFailed(nil)
	a.Queue(review.CIFailures(a.prs[:1]), false)
	a.takeRoutes()
	a.Finish(Result{Agent: "t1", Err: review.ErrDeliveryUnknown})
	if got := a.NewlyFailed(a.prs[:1]); len(got) != 0 {
		t.Fatal("repeated unconfirmed report")
	}
}

func TestCIWatcherDoesNotSendFirstScanOrRepeatDeliveredFailure(t *testing.T) {
	first := review.Check{Name: "unit", State: review.Failing, Outcome: "FAILURE", RunID: 10, JobID: 11}
	newCheck := review.Check{Name: "build", State: review.Failing, Outcome: "FAILURE", RunID: 10, JobID: 12}
	pr := review.PR{Number: 8, Checks: []review.Check{first}}
	var delivery Engine
	if got := delivery.NewlyFailed([]review.PR{pr}); len(got) != 0 {
		t.Fatalf("first scan sent existing failures: %+v", got)
	}
	pr.Checks = append(pr.Checks, newCheck)
	pending := delivery.NewlyFailed([]review.PR{pr})
	if len(pending) != 1 || pending[0].Check.JobID != 12 {
		t.Fatalf("expected only the newly failed job: %+v", pending)
	}
	if got := delivery.NewlyFailed([]review.PR{pr}); len(got) != 1 {
		t.Fatalf("failed or busy deliveries should be eligible to retry: %+v", got)
	}
	delivery.remember(pending)
	if got := delivery.NewlyFailed([]review.PR{pr}); len(got) != 0 {
		t.Fatalf("delivered failure repeated: %+v", got)
	}
}

func TestRecoveryRequiresAnotherObservedFailure(t *testing.T) {
	a := fixture()
	pr := &a.prs[0]
	pr.HeadOID = "initial"
	a.Queue(review.CIFailures(a.prs[:1]), false)
	if len(a.takeRoutes()) != 1 {
		t.Fatal("missing initial delivery")
	}
	setState := func(state review.Filter, want int) {
		t.Helper()
		pr.Checks = []review.Check{{State: state}}
		if got := a.UpdateRoutes(a.prs, a.agents, nil); len(got) != want || want == 1 && got[0] != pr.Number {
			t.Fatalf("%s on %s recovered %v, want %d", state, pr.HeadOID, got, want)
		}
	}
	setState(review.Passing, 1)
	a.Finish(Result{Agent: "t1"})
	if a.history[1].Status != recoveredStatus {
		t.Fatal("late receipt replaced recovery")
	}
	setState(review.Passing, 0)
	setState(review.Pending, 0)
	setState(review.Passing, 0)
	pr.HeadOID = "next"
	setState(review.Pending, 0)
	setState(review.Passing, 0)
	setState(review.Failing, 0)
	setState(review.Pending, 0)
	setState(review.Passing, 1)
	setState(review.Passing, 0)
}

func TestLateDeliveryDoesNotOverwriteNewCommit(t *testing.T) {
	a := fixture()
	first := review.CIFailures(a.prs[:1])
	a.Queue(first, false)
	a.takeRoutes()
	a.prs[0].HeadOID = "next"
	a.UpdateRoutes(a.prs, a.agents, nil)
	a.Finish(Result{Agent: "t1"})
	if h := a.history[1]; h.SHA != "next" || h.Status != newCommit {
		t.Fatal(h)
	}
	if _, ok := a.seen[deliveryID(first[0])]; !ok {
		t.Fatal("old delivery result was lost")
	}
}

func TestRepositoryFailuresRequireManualExplicitDelivery(t *testing.T) {
	f := review.CIFailure{Check: review.Check{State: review.Failing, Outcome: "failure", RunID: 7, JobID: 8}}
	a := fixture()
	a.Queue([]review.CIFailure{f}, true)
	a.agent = "explicit"
	a.Queue([]review.CIFailure{f}, false)
	invalid := f
	invalid.Check.Outcome = "cancelled"
	a.Queue([]review.CIFailure{invalid}, true)
	if len(a.queue) != 0 {
		t.Fatal(a.queue)
	}
	a.Queue([]review.CIFailure{f}, true)
	a.Queue([]review.CIFailure{f}, true)
	if jobs := a.takeRoutes(); len(jobs) != 1 || jobs[0].failures[0] != f {
		t.Fatal(jobs)
	}
	a.Finish(Result{Agent: "explicit", Err: review.ErrAgentBusy})
	a.Retry()
	if jobs, _ := a.take(nil); len(jobs) != 1 || jobs[0].failures[0] != f {
		t.Fatal(jobs)
	}
}

func TestConcurrentRecoveriesCancelEveryRetry(t *testing.T) {
	a := fixture()
	a.Queue(review.CIFailures(a.prs[:2]), true)
	a.takeRoutes()
	for _, agent := range []string{"t2", "t1"} {
		a.Finish(Result{Agent: agent, Err: review.ErrAgentBusy})
	}
	for i := range 2 {
		a.prs[i].Checks = a.prs[i].Checks[2:]
	}
	a.UpdateRoutes(a.prs, a.agents, nil)
	tasks, skipped := a.take(a.prs)
	if len(tasks) != 0 || a.HasRetry() || len(skipped) != 2 || skipped[0] != (Skip{ChecksChanged, 2}) || skipped[1] != (Skip{ChecksChanged, 1}) {
		t.Fatalf("tasks %v, skipped %v, retry %v", tasks, skipped, a.retry)
	}
}
