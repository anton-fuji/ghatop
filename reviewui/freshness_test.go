package reviewui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestFreshnessAcrossFailureAndRecovery(t *testing.T) {
	a := mouseApp()
	a.View.Source = "github"
	a.View.Repo = "team/project"
	loop := newEventLoop(a, nil, nil, nil)
	ctx := t.Context()
	loop.acceptRefresh(ctx, fetchResult{prs: a.prs, fullFetch: true})
	last := a.lastRefresh
	for duration, want := range map[time.Duration]string{9 * time.Second: "↻ 9s", 90 * time.Second: "↻ 1m", time.Hour: "↻ 1h"} {
		if got, _ := a.freshnessLabel(last.Add(duration), 24); got != want {
			t.Errorf("age %v got %s", duration, got)
		}
	}
	loop.acceptRefresh(ctx, fetchResult{err: errors.New("network down")})
	if !loop.fullNext {
		t.Fatal("expected full retry after a refresh error")
	}
	a.status = message{}
	for _, w := range []int{22, 32, 84, 120} {
		a.width = w
		var out strings.Builder
		if err := screen.NewRenderer(&out).Draw(a.frame()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "!") || !strings.Contains(out.String(), "?") || !a.lastRefresh.Equal(last) {
			t.Fatalf("lost error, help or timestamp at %d: %q", w, out.String())
		}
	}
	loop.acceptRefresh(ctx, fetchResult{prs: a.prs, automatic: true})
	if a.refreshFailed || loop.fullNext || loop.lastFullFetch.IsZero() {
		t.Fatal("refresh did not clear error or retain last full fetch")
	}
}

func TestHighlightOnlyChangedJob(t *testing.T) {
	a := mouseApp()
	a.View.Source = "local" // No GitHub freshness timer.
	a.openTab(checksTab)
	next := append([]review.PR(nil), a.prs...)
	first := next[0].Checks
	changed := first[0]
	changed.State = review.Passing
	next[0].Checks = []review.Check{first[1], changed, first[2], {JobID: 4, Name: "new", State: review.Failing}}
	a.applyRefresh(fetchResult{automatic: true, prs: next}, pageKey{})
	if len(a.changedChecks) != 1 || a.changedChecks[identity(1, changed)].IsZero() || !a.changedChecks[identity(2, changed)].IsZero() {
		t.Fatalf("changed checks: %v", a.changedChecks)
	}
	for _, mode := range []checkPane{summaryPane, graphPane} {
		a.showChecks(mode)
		var out strings.Builder
		if err := screen.NewRenderer(&out).Draw(a.frame()); err != nil {
			t.Fatal(err)
		}
		if strings.Count(out.String(), "✦") != 1 {
			t.Errorf("missing or duplicate marker in mode %v: %q", mode, out.String())
		}
	}
	id := identity(1, changed)
	until := a.changedChecks[id]
	a.applyRefresh(fetchResult{prs: next}, pageKey{})
	if !a.changedChecks[id].Equal(until) {
		t.Fatal("manual refresh changed highlight duration")
	}
	a.changedChecks[id] = time.Now().Add(-time.Second)
	a.frame()
	if len(a.changedChecks) != 0 || a.freshnessTick(time.Now()) != nil {
		t.Fatal("expired highlight kept timer active")
	}
}

func TestPollUsesFullDetailsAfterFailureAndPeriodically(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	script := `#!/bin/sh
case "${10}" in
 *labels*) title=full ;;
 *) title=poll ;;
esac
printf '[{"number":1,"title":"%s","updatedAt":"2026-12-10T10:00:00Z","headRefOid":"a"}]' "$title"
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	a := mouseApp()
	a.View.Source = "github"
	a.View.Repo = "team/project"
	a.View.Scope = "all"
	src, err := review.ResolveSource("github", nil)
	if err != nil {
		t.Fatal(err)
	}
	loop := newEventLoop(a, src, nil, nil)
	ctx := t.Context()
	check := func(automatic bool, want string) {
		t.Helper()
		loop.refresh(ctx, automatic)
		result := <-loop.fetched
		if result.err != nil || len(result.prs) != 1 || result.prs[0].Title != want {
			t.Fatalf("want %s, got %+v", want, result)
		}
		loop.acceptRefresh(ctx, result)
	}
	check(false, "full")
	check(true, "poll")
	loop.acceptRefresh(ctx, fetchResult{err: errors.New("offline")})
	check(true, "full")
	check(true, "poll")
	loop.lastFullFetch = time.Now().Add(-5 * time.Minute)
	check(true, "full")
	check(false, "full")
}
