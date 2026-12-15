package reviewui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestCIActivityTransitions(t *testing.T) {
	var a ciActivity
	var before []review.PR
	observe := func(state review.Filter, sha string) {
		after := []review.PR{{Number: 41, HeadOID: sha, Checks: []review.Check{{State: state}}}}
		a.observe(before, after)
		a.observe(after, after)
		before = after
	}
	observe(review.Passing, "a")
	observe(review.Failing, "a")
	a.delivery([]review.CIFailure{{PRNumber: 41}, {PRNumber: 41}}, message{en: "sent"})
	observe(review.Pending, "b")
	observe(review.Passing, "b")
	want := []string{"× CI failed", "sent", "New commit", "○ CI pending", "✓ Recovered"}
	if len(a.events) != len(want) {
		t.Fatal(a.events)
	}
	for i, e := range a.events {
		if e.label.en != want[i] {
			t.Fatal(e)
		}
	}
	for i := 1; i <= 101; i++ {
		a.add(i, "", message{})
	}
	if len(a.events) != 100 || a.events[0].pr != 2 {
		t.Fatal("unexpected retention")
	}
}

func TestContextFromLog(t *testing.T) {
	a := linkApp(t)
	a.openTab(checksTab)
	a.openJobLog()
	v := a.jobLog
	a.pages[v.key()] = pageData{log: review.JobLog{FailedStep: "test", Lines: []string{"secret", "filters_test.go:24: secret"}}}
	v.errors = []int{1}
	for _, k := range ":context\r" {
		a.handleKey(t.Context(), k, nil, nil)
	}
	snapshot := a.panel.snapshot
	if !json.Valid([]byte(snapshot)) || strings.Contains(snapshot, "secret") || !strings.Contains(snapshot, "filters_test.go:24") || !strings.Contains(snapshot, "failed_step") {
		t.Fatal(snapshot)
	}
	a.handleKey(t.Context(), 27, nil, nil)
	if a.jobLog != v || a.panel.kind != 0 {
		t.Fatal("lost log selection")
	}
}

func TestContextRequiresExplicitRunAfterReplacement(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	a := linkApp(t)
	a.openTab(checksTab)
	pr := a.prs[0]
	pr.Checks = []review.Check{{State: review.Failing, Name: "replacement", RunID: 22, JobID: 3}}
	a.applyRefresh(fetchResult{automatic: true, prs: []review.PR{pr}}, pageKey{})
	for _, key := range ":context\ry" {
		a.handleKey(t.Context(), key, nil, nil)
	}
	if !a.runReplaced || a.panel.kind != showContext || a.panel.snapshot != "" || a.linkResult != nil || len(a.selectedFailures()) != 0 {
		t.Fatal("replacement job was available for sharing")
	}
	for _, key := range "\x1b4:context\r" {
		a.handleKey(t.Context(), key, nil, nil)
	}
	if !strings.Contains(a.panel.snapshot, "replacement") {
		t.Fatal("explicit selection did not restore sharing")
	}
}
