package notification

import (
	"bytes"
	"os"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func loadWatcher(t *testing.T, agent string) *watcher {
	t.Helper()
	a := fixture()
	if err := a.Open("example/project", "all", agent); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	a.UpdateRoutes(a.prs, map[int]string{1: "t1", 2: "t2"}, nil)
	return a
}

func saveWatcher(t *testing.T, a *watcher) {
	t.Helper()
	if !a.checkpoint() {
		t.Fatal(a.Err())
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRestartComparesFreshFailuresToSavedBaseline(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	if got := a.NewlyFailed(a.prs[:1]); len(got) > 0 {
		t.Fatal("existing failures must be suppressed")
	}
	saveWatcher(t, a)
	b := loadWatcher(t, "auto")
	b.Queue(b.NewlyFailed(b.prs[:2]), false)
	tasks := b.takeRoutes()
	if len(tasks) != 1 || tasks[0].agent != "t2" {
		t.Fatal("failed to detect failures during downtime")
	}
	b.Finish(Result{Agent: "t2"})
	saveWatcher(t, b)
	c := loadWatcher(t, "auto")
	if len(c.NewlyFailed(c.prs[:2])) != 0 || c.history[2].Status != delivered {
		t.Fatal("lost delivery history")
	}
	d := loadWatcher(t, "another-agent")
	if d.baseline {
		t.Fatal("shared history between targets")
	}
}

func TestRestartManualBusyAndInterrupted(t *testing.T) {
	for _, agent := range []string{"auto", "named"} {
		t.Run(agent, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			a := loadWatcher(t, agent)
			a.NewlyFailed(nil)
			failures := review.CIFailures(a.prs[:1])
			failures[0].FailedStep = "Run tests"
			failures[0].BaselineRunID, failures[0].BaselineJobID = 17, 18
			a.Queue(failures, true)
			tasks := a.takeRoutes()
			if len(tasks) != 1 {
				t.Fatal(tasks)
			}
			a.Finish(Result{Agent: tasks[0].agent, Err: review.ErrAgentBusy})
			saveWatcher(t, a)
			b := loadWatcher(t, agent)
			b.ResumeManual(b.prs)
			b.Queue(b.NewlyFailed(b.prs[:1]), false)
			tasks = b.takeRoutes()
			if len(tasks) != 1 || !tasks[0].manual || tasks[0].failures[0].FailedStep != "Run tests" || tasks[0].failures[0].BaselineRunID != 17 || tasks[0].failures[0].BaselineJobID != 18 {
				t.Fatal("busy reports were lost or duplicated")
			}
			saveWatcher(t, b) // Exit after dispatch, before the result arrives.
			c := loadWatcher(t, agent)
			interrupted, _ := c.ResumeManual(c.prs)
			if len(c.queue) != 0 || len(c.NewlyFailed(c.prs[:1])) != 0 || !interrupted {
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
			a.NewlyFailed(nil)
			a.Queue(review.CIFailures(a.prs[:1]), true)
			saveWatcher(t, a)
			b := loadWatcher(t, "auto")
			switch change {
			case "agent":
				b.agents[1] = "t9"
			case "commit":
				b.prs[0].HeadOID = "new"
			case "passed":
				b.prs[0].Checks = nil
			case "closed":
				b.prs = nil
			}
			b.ResumeManual(b.prs)
			if len(b.queue) != 0 {
				t.Fatal("stale retry survived refresh")
			}
			if change == "agent" {
				b.Queue(b.NewlyFailed(b.prs[:1]), false)
				if len(b.queue) > 0 {
					t.Fatal("manual retry rerouted through watch mode")
				}
			}
		})
	}
}

func TestCIStateLockPrivacyAndCorruption(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	var other Engine
	if err := other.Open("example/project", "all", "auto"); err == nil {
		t.Fatal("duplicate writer acquired lock")
	}
	a.prs[0].Checks[0].Name = "private job name"
	a.prs[0].Title = "private PR body"
	a.Queue(review.CIFailures(a.prs[:1]), true)
	saveWatcher(t, a)
	data, err := os.ReadFile(a.store.path)
	if err != nil || bytes.Contains(data, []byte("private")) {
		t.Fatalf("state contains raw report or read failed: %v", err)
	}
	st, err := os.Stat(a.store.path)
	if err != nil || st.Mode().Perm()&0077 != 0 {
		t.Fatal("state is accessible to other users")
	}
	if err := os.WriteFile(a.store.path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := other.Open("example/project", "all", "auto"); err == nil {
		t.Fatal("invalid state accepted")
	}
}

func TestRouteParallelismIsBoundedAndSerialPerAgent(t *testing.T) {
	a := fixture()
	for i := 1; i <= 7; i++ {
		if i > len(a.prs) {
			a.prs = append(a.prs, review.PR{Number: i, Checks: a.prs[0].Checks})
		}
		a.agents[i] = "t" + string(rune('a'+i))
	}
	a.agents[2] = a.agents[1]
	a.Queue(review.CIFailures(a.prs), false)
	tasks := a.takeRoutes()
	if len(tasks) != MaxParallel || len(a.active) != len(tasks) || tasks[1].number != 3 {
		t.Fatalf("parallel scheduling: %+v", tasks)
	}
	a.Finish(Result{Agent: tasks[2].agent})
	if got := a.takeRoutes(); len(got) != 1 || got[0].number != 6 {
		t.Fatal("one busy agent blocked other destinations")
	}
	a.Finish(Result{Agent: tasks[0].agent})
	if got := a.takeRoutes(); len(got) != 1 || got[0].number != 2 {
		t.Fatal("queued destination did not resume")
	}
}

func TestRestartWaitsForSuccessfulAgentDiscovery(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	a.Queue(review.CIFailures(a.prs[:1]), true)
	saveWatcher(t, a)
	b := loadWatcher(t, "auto")
	b.UpdateRoutes(b.prs, nil, review.ErrAgentChanged)
	b.ResumeManual(b.prs)
	if len(b.takeRoutes()) != 0 {
		t.Fatal("sent before verifying the destination")
	}
	saveWatcher(t, b)
	c := loadWatcher(t, "auto")
	c.ResumeManual(c.prs)
	if got := c.takeRoutes(); len(got) != 1 || got[0].agent != "t1" {
		t.Fatal("temporary discovery error dropped pending report")
	}
}

func TestVersionOneStateCompatibility(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := loadWatcher(t, "auto")
	path := a.store.path
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	original := []byte(`{"Version":1,"Baseline":true,"Seen":{},"Pinned":{"id":"t1"},"History":{"1":{"Agent":"t1","SHA":"abc","JA":"共有済み","EN":"Delivered","Recovered":false}},"Manual":null,"InFlight":{}}`)
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	b := fixture()
	if err := b.Open("Example/Project", "all", "auto"); err != nil {
		t.Fatal(err)
	}
	b.prs[0].HeadOID = "abc"
	b.UpdateRoutes(b.prs, map[int]string{1: "t1"}, nil)
	if agent, status := b.Route(1); agent != "t1" || status != delivered {
		t.Fatal(agent, status)
	}
	saveWatcher(t, b)
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, original) {
		t.Fatalf("changed version 1 format: %s (%v)", data, err)
	}
}
