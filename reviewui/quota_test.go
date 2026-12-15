package reviewui

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestQuotaModal(t *testing.T) {
	for _, lang := range []string{"ja", "en"} {
		for _, size := range [][2]int{{22, 9}, {32, 12}, {120, 28}} {
			a := demoDashboard(t, lang, size[0], size[1])
			press := func(s string) {
				for _, k := range s {
					a.handleKey(t.Context(), k, nil, nil)
				}
			}
			press("j")
			before := dashboardText(t, a)
			press(":api\rjr")
			if got := dashboardText(t, a); !strings.Contains(got, "REST") || !strings.Contains(got, "GraphQL") || !strings.Contains(got, "Esc") || a.quota.pending != nil {
				t.Fatal(got)
			}
			clickAt(t, a, image.Pt(0, 0), 100)
			if a.quota.open || dashboardText(t, a) != before {
				t.Fatal("popup changed underlying selection")
			}
		}
	}
}

func TestQuotaOnlySamplesOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(`#!/bin/sh
[ "$*" = "api rate_limit" ] || exit 2
echo '{"resources":{"core":{"limit":5000,"remaining":40},"graphql":{"limit":5000,"remaining":4000}}}'
`), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	a := demoDashboard(t, "en", 120, 28)
	a.View.Source = "github"
	a.View.Repo = "team/project"
	a.requestQuota(t.Context(), false)
	ch := a.quota.pending
	a.requestQuota(t.Context(), true)
	if ch == nil || a.quota.pending != ch {
		t.Fatal("overlapping samples")
	}
	a.acceptQuota(<-ch)
	if got := dashboardText(t, a); !strings.Contains(got, "! API 1%") {
		t.Fatal(got)
	}
	a.requestQuota(t.Context(), false)
	if a.quota.pending != nil {
		t.Fatal("queried twice")
	}
	a.acceptQuota(quotaResult{err: errors.New("private-error-text")})
	if strings.Contains(dashboardText(t, a), "! API") {
		t.Fatal("stale quota")
	}
	a.quota.open = true
	if got := dashboardText(t, a); !strings.Contains(got, "Stale") || strings.Contains(got, "private-error-text") {
		t.Fatal(got)
	}
	a.poll.throttle(time.Now(), errors.New("HTTP 429"))
	a.requestQuota(t.Context(), true)
	if a.quota.pending != nil {
		t.Fatal("quota query during cooldown")
	}
}

func TestDetailRetryOnlyWhileVisible(t *testing.T) {
	a := demoDashboard(t, "en", 32, 12)
	a.View.Source = "github"
	a.pages = make(map[pageKey]pageData)
	a.openTab(conversationTab)
	key, _ := a.pageRequest()
	now := time.Now()
	for _, err := range []error{context.DeadlineExceeded, review.ErrGitHubTemporary, review.ErrGitHubNetwork} {
		d := pageData{err: err}
		a.finishPage(key, d, now)
		a.checkDetailRetry(now.Add(2 * time.Second))
		if a.pages[key].err == nil || !strings.Contains(a.footerStatus(32), "Retry in") {
			t.Fatal("no wait")
		}
		a.checkDetailRetry(now.Add(3 * time.Second))
		if _, ok := a.pages[key]; ok {
			t.Fatal("page not retried")
		}
		a.finishPage(key, d, now)
		a.checkDetailRetry(now.Add(time.Minute))
		if a.pages[key].err == nil || a.retry != (detailRetry{}) {
			t.Fatal("repeated retry")
		}
		a.handleViewKey('r', func(bool) { t.Fatal("retried entire repo") })
		if _, ok := a.pages[key]; ok {
			t.Fatal("manual retry failed")
		}
	}
	a.finishPage(key, pageData{err: review.ErrGitHubNetwork}, now)
	a.openTab(filesTab)
	a.checkDetailRetry(now.Add(time.Minute))
	if a.pages[key].err == nil || a.retry != (detailRetry{}) {
		t.Fatal("retried hidden page")
	}
	a.finishPage(key, pageData{err: review.ErrGitHubAccess}, now)
	if !a.retry.due.IsZero() {
		t.Fatal("retried forbidden page")
	}
}

func TestOmittedLogLineNumbers(t *testing.T) {
	a := demoDashboard(t, "en", 32, 12)
	a.openTab(checksTab)
	a.openJobLog()
	v := a.jobLog
	log := review.JobLog{Lines: []string{"normal", "##[error]bad"}, FailedLine: 1, Truncated: true, OmittedBefore: 2999, OmittedAfter: 70}
	a.pages = map[pageKey]pageData{v.key(): {log: log}}
	for _, zoom := range []bool{false, true} {
		a.zoom.active = zoom
		text := dashboardText(t, a)
		for _, part := range []string{"3001", "↑2999", "↓70"} {
			if !strings.Contains(text, part) {
				t.Fatal(text)
			}
		}
	}
	a.searchJobLog("bad")
	if !strings.Contains(a.status.en, "3001") {
		t.Fatal(a.status)
	}
}

func TestQuotaSaverBoundary(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.View.Source, a.View.Repo = "github", "example/repo"
	a.Adaptive, a.RefreshInterval = true, 30*time.Second
	now := time.Now()
	a.lastRefresh = now
	for _, tc := range []struct {
		remaining   int
		label, mode string
	}{
		{501, "API >10%", "SYNC"}, {500, "! API 10%", "SAVER"}, {499, "! API 9%", "SAVER"},
	} {
		a.acceptQuota(quotaResult{data: review.APIQuota{REST: review.Quota{Remaining: &tc.remaining, Limit: 5000}}})
		a.scheduleSync(now, nil)
		got := dashboardText(t, a)
		if !strings.Contains(got, tc.label) || !strings.Contains(got, tc.mode) {
			t.Fatalf("remaining %d: %s", tc.remaining, got)
		}
	}
}
