package reviewui

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestMotionFollowsVisibleActivity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := mouseApp()
		a.View.Source = "github"
		a.View.Repo = "example/repo"
		a.View.Filter = review.All
		a.prs = a.prs[:1]
		a.prs[0].Checks = []review.Check{{JobID: 4, Name: "build", State: review.Pending, Outcome: "QUEUED"}}
		quiet := func() {
			t.Helper()
			a.frame()
			if a.freshnessTick(time.Now()) != nil {
				t.Fatal("idle view requested an extra frame")
			}
		}
		animated := func(want string) {
			t.Helper()
			first := dashboardText(t, a)
			tick := a.freshnessTick(time.Now())
			if tick == nil || !strings.Contains(first, want) {
				t.Fatalf("missing motion on %q: %s", want, first)
			}
			start := time.Now()
			<-tick
			if time.Since(start) > motionInterval || dashboardText(t, a) == first {
				t.Fatalf("no new frame on %q", want)
			}
		}
		quiet()
		a.loading = true
		animated("FETCH")
		a.loading = false
		a.prs[0].Checks[0].Outcome = "IN_PROGRESS"
		a.View.Filter = review.Failing
		quiet()
		a.View.Filter = review.All
		animated("build")
		a.openTab(checksTab)
		animated("build")
		a.helpOpen = true
		quiet()
		a.helpOpen = false
		a.showChecks(graphPane)
		animated("build")
		a.showChecks(historyPane)
		quiet()
		a.openTab(checksTab)
		a.prs[0].Checks[0].State = review.Passing
		a.prs[0].Checks[0].Outcome = "SUCCESS"
		quiet()
	})
}

func TestMotionTransitionAndExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := mouseApp()
		a.openTab(checksTab)
		next := append([]review.PR(nil), a.prs...)
		next[0].Checks = append([]review.Check(nil), next[0].Checks...)
		next[0].Checks[0].State = review.Passing
		a.applyRefresh(fetchResult{prs: next, automatic: true}, pageKey{})
		time.Sleep(time.Second)
		a.applyRefresh(fetchResult{prs: next, automatic: true}, pageKey{})
		got := dashboardText(t, a)
		if !strings.Contains(got, "×→✓") || strings.Count(got, "✦") != 1 {
			t.Fatal(got)
		}
		time.Sleep(highlightPeriod - time.Second)
		got = dashboardText(t, a)
		if strings.Contains(got, "×→✓") || strings.Contains(got, "✦") || len(a.motion.previous) != 0 {
			t.Fatal(got)
		}
	})
}
