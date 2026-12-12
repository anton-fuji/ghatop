package reviewui

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func loadWatcher(t *testing.T, agent string) *app {
	t.Helper()
	a := routedApp()
	a.Agent = agent
	a.View.Repo, a.View.Scope = "example/project", "all"
	state, err := a.openCIState()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { state.lock.Close() })
	a.updateRoutes(fetchResult{agents: map[int]string{1: "t1", 2: "t2"}})
	return a
}

func saveWatcher(t *testing.T, a *app) {
	t.Helper()
	if !a.checkpointCI() {
		t.Fatal(a.state.err)
	}
	if err := a.state.lock.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRestartComparesFreshFailuresToSavedBaseline(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	if got := a.delivery.newlyFailed(a.prs[:1]); len(got) > 0 {
		t.Fatal("existing failures must be suppressed")
	}
	saveWatcher(t, a)
	b := loadWatcher(t, "auto")
	b.queueRoutes(b.delivery.newlyFailed(b.prs[:2]), false)
	tasks := b.takeRoutes()
	if len(tasks) != 1 || tasks[0].agent != "t2" {
		t.Fatal("failed to detect failures during downtime")
	}
	b.finishRoute(deliveryResult{agent: "t2"})
	saveWatcher(t, b)
	c := loadWatcher(t, "auto")
	if len(c.delivery.newlyFailed(c.prs[:2])) != 0 || !strings.Contains(c.routeLabel(c.prs[1]), "Delivered") {
		t.Fatal("lost delivery history")
	}
	d := loadWatcher(t, "another-agent")
	if d.delivery.baseline {
		t.Fatal("shared history between targets")
	}
}

func TestRestartManualBusyAndInterrupted(t *testing.T) {
	for _, agent := range []string{"auto", "named"} {
		t.Run(agent, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			a := loadWatcher(t, agent)
			a.delivery.newlyFailed(nil)
			failures := a.selectedFailures()
			failures[0].FailedStep = "Run tests"
			a.queueRoutes(failures, true)
			tasks := a.takeRoutes()
			if len(tasks) != 1 {
				t.Fatal(tasks)
			}
			a.finishRoute(deliveryResult{agent: tasks[0].agent, err: review.ErrAgentBusy})
			saveWatcher(t, a)
			b := loadWatcher(t, agent)
			b.resumeManual()
			b.queueRoutes(b.delivery.newlyFailed(b.prs[:1]), false)
			tasks = b.takeRoutes()
			if len(tasks) != 1 || !tasks[0].manual || tasks[0].failures[0].FailedStep != "Run tests" {
				t.Fatal("busy reports were lost or duplicated")
			}
			saveWatcher(t, b) // Exit after dispatch, before the result arrives.
			c := loadWatcher(t, agent)
			c.resumeManual()
			if len(c.routing.queue) != 0 || len(c.delivery.newlyFailed(c.prs[:1])) != 0 || !strings.Contains(c.status.en, "unconfirmed") {
				t.Fatal("in-flight report automatically repeated")
			}
		})
	}
}

func TestRestoredRetryRequiresSamePRCommitAndAgent(t *testing.T) {
	for _, change := range []string{"commit", "agent", "passed", "closed"} {
		t.Run(change, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			a := loadWatcher(t, "auto")
			a.delivery.newlyFailed(nil)
			a.queueRoutes(a.selectedFailures(), true)
			saveWatcher(t, a)
			b := loadWatcher(t, "auto")
			switch change {
			case "agent":
				b.routing.agents[1] = "t9"
			case "commit":
				b.prs[0].HeadOID = "new"
			case "passed":
				b.prs[0].Checks = nil
			case "closed":
				b.prs = nil
			}
			b.resumeManual()
			if len(b.routing.queue) != 0 {
				t.Fatal("stale retry survived refresh")
			}
			if change == "agent" {
				b.queueRoutes(b.delivery.newlyFailed(b.prs[:1]), false)
				if len(b.routing.queue) > 0 {
					t.Fatal("manual retry rerouted through watch mode")
				}
			}
		})
	}
}

func TestCIStateLockPrivacyAndCorruption(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	other := *a
	if _, err := other.openCIState(); err == nil {
		t.Fatal("duplicate writer acquired lock")
	}
	a.prs[0].Checks[0].Name = "private job name"
	a.prs[0].Title = "private PR body"
	a.queueRoutes(a.selectedFailures(), true)
	saveWatcher(t, a)
	data, err := os.ReadFile(a.state.path)
	if err != nil || bytes.Contains(data, []byte("private")) {
		t.Fatalf("state contains raw report or read failed: %v", err)
	}
	st, err := os.Stat(a.state.path)
	if err != nil || st.Mode().Perm()&0077 != 0 {
		t.Fatal("state is accessible to other users")
	}
	if err := os.WriteFile(a.state.path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := other.openCIState(); err == nil {
		t.Fatal("invalid state accepted")
	}
}

func TestRouteParallelismIsBoundedAndSerialPerAgent(t *testing.T) {
	a := routedApp()
	for i := 1; i <= 7; i++ {
		if i > len(a.prs) {
			a.prs = append(a.prs, review.PR{Number: i, Checks: a.prs[0].Checks})
		}
		a.routing.agents[i] = "t" + string(rune('a'+i))
	}
	a.routing.agents[2] = a.routing.agents[1]
	a.queueRoutes(review.CIFailures(a.prs), false)
	tasks := a.takeRoutes()
	if len(tasks) != maxParallelRoutes || len(a.routing.active) != len(tasks) || tasks[1].number != 3 {
		t.Fatalf("parallel scheduling: %+v", tasks)
	}
	a.finishRoute(deliveryResult{agent: tasks[2].agent})
	if got := a.takeRoutes(); len(got) != 1 || got[0].number != 6 {
		t.Fatal("one busy agent blocked other destinations")
	}
	a.finishRoute(deliveryResult{agent: tasks[0].agent})
	if got := a.takeRoutes(); len(got) != 1 || got[0].number != 2 {
		t.Fatal("queued destination did not resume")
	}
}

func TestRestartWaitsForSuccessfulAgentDiscovery(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	a.queueRoutes(a.selectedFailures(), true)
	saveWatcher(t, a)
	b := loadWatcher(t, "auto")
	b.updateRoutes(fetchResult{routeErr: review.ErrAgentChanged})
	b.resumeManual()
	if len(b.takeRoutes()) != 0 {
		t.Fatal("sent before verifying the destination")
	}
	saveWatcher(t, b)
	c := loadWatcher(t, "auto")
	c.resumeManual()
	if got := c.takeRoutes(); len(got) != 1 || got[0].agent != "t1" {
		t.Fatal("temporary discovery error dropped pending report")
	}
}
