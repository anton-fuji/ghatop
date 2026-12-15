package reviewui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Measure the filtered jobs view separately from the 30-entry recent runs list.
// Exclude network and terminal I/O, but include composing and diffing the frame.
func BenchmarkActions500Jobs(b *testing.B) {
	a := demoDashboard(b, "en", 120, 28)
	a.runs.open = true
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 1, Name: "CI"}}})
	a.runs.OpenJobs()
	jobs := make([]review.RepositoryJob, 500)
	for i := range jobs {
		jobs[i] = review.RepositoryJob{ID: int64(i + 1), RunID: 1, Name: fmt.Sprintf("build / matrix %d", i), Status: "completed", Conclusion: "failure"}
	}
	a.acceptRuns(actionsview.Result{Jobs: jobs})
	a.runs.SetQuery("job:matrix status:failure")
	a.runs.Select(250)
	renderer := screen.NewRenderer(io.Discard)
	b.ReportAllocs()
	for b.Loop() {
		jobs[249], jobs[250] = jobs[250], jobs[249]
		a.acceptRuns(actionsview.Result{Jobs: jobs})
		if err := renderer.Draw(a.frame()); err != nil {
			b.Fatal(err)
		}
	}
	if row, ok := a.runs.Selected(); !ok || row.ID != 251 {
		b.Fatal("selected job changed")
	}
}

// Keep the input near both the 8 MiB download and 2,500-line viewport limits.
// Measure the initial layout independently from scrolling an already wrapped log.
func BenchmarkLargeJobLog(b *testing.B) {
	lines := make([]string, 2500)
	for i := range lines {
		lines[i] = fmt.Sprintf("step %04d %s", i, strings.Repeat("0123456789abcdef", 208))
	}
	lines[2400] = "##[error] failed"
	for _, mode := range []string{"open", "scroll"} {
		b.Run(mode, func(b *testing.B) {
			a := demoDashboard(b, "en", 120, 28)
			a.openRunLog(review.Check{RunID: 10, JobID: 101, Name: "build", State: review.Failing})
			a.pages = map[pageKey]pageData{a.jobLog.key(): {log: review.JobLog{Lines: lines, FailedLine: 2400}}}
			renderer := screen.NewRenderer(io.Discard)
			if mode == "scroll" {
				if err := renderer.Draw(a.frame()); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				if mode == "open" {
					a.jobLog.Reset()
				} else {
					a.jobLog.Top ^= 1
				}
				if err := renderer.Draw(a.frame()); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Simulate 10,000 poll completions without waiting for the real poll interval.
// Assert bounds on app-owned state, not heap size (which varies by Go version).
func TestRefreshSoak(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.View.Source = "github"
	a.RefreshInterval = 30 * time.Second
	a.pages = make(map[pageKey]pageData)
	loop := newEventLoop(a, nil, nil, nil)
	var baseline, final runtime.MemStats
	for i := 1; i <= 10000; i++ {
		if i%100 == 0 {
			previous := a.lastRefresh
			loop.acceptRefresh(t.Context(), fetchResult{automatic: true, err: review.ErrGitHubNetwork})
			if !a.refreshFailed || a.lastRefresh != previous || !loop.fullNext {
				t.Fatalf("lost snapshot or retry after failure at %d", i)
			}
		}
		check := review.Check{Name: "test", Workflow: "CI", RunID: int64(i), JobID: int64(i), State: review.Failing}
		pr := review.PR{Number: 41, HeadOID: fmt.Sprint(i), Checks: []review.Check{check}}
		loop.acceptRefresh(t.Context(), fetchResult{automatic: true, prs: []review.PR{pr}})
		if a.refreshFailed || a.poll.failures != 0 || a.selected != 41 || len(a.pages) != 0 || len(a.activity.tracking) != 1 || len(a.activity.events) > 100 {
			t.Fatalf("unexpected state at poll %d: failed=%t, selected=%d, pages=%d, tracking=%d, events=%d", i, a.refreshFailed, a.selected, len(a.pages), len(a.activity.tracking), len(a.activity.events))
		}
		a.pages[pageKey{tab: historyTab, pr: 41, run: int64(i)}] = pageData{}
		if i == 1000 {
			runtime.GC()
			runtime.ReadMemStats(&baseline)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&final)
	runtime.KeepAlive(a)
	t.Logf("process heap after GC at 1,000 and 10,000 refreshes: %d and %d bytes", baseline.HeapAlloc, final.HeapAlloc)
}

// A failed middle page must not replace a complete list with partial results.
// Recover with reversed order to prove that the selected job is still pinned.
func TestActionsPaginationInterruption(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("GH_HOST", "github.com")
	const script = `#!/bin/sh
case "$2" in
  "repos/team/project/actions/runs/101/jobs?filter=latest&per_page=100&page="[123]) ;;
  *) exit 64 ;;
esac
page=${2##*=}
if [ "$page" = 2 ] && [ -n "$FAIL_PAGE" ]; then
  echo "$FAIL_PAGE" >&2
  exit 1
fi
i=$(((page-1)*100+1))
end=$((page*100))
printf '{"total_count":250,"jobs":['
while [ "$i" -le "$end" ] && [ "$i" -le 250 ]; do
  id=$i
  if [ "$REVERSE" = yes ]; then id=$((251-i)); fi
  printf '%s{"id":%s,"run_id":101,"name":"matrix %s","status":"completed","conclusion":"failure"}' "$sep" "$id" "$id"
  sep=,
  i=$((i+1))
done
echo ']}'
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	a := demoDashboard(t, "en", 120, 28)
	a.View.Source, a.View.Scope, a.View.Repo = "github", "all", "team/project"
	a.runs.open = true
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 101, Name: "CI", Status: "completed"}}})
	a.runs.OpenJobs()
	refresh := func(fail, reverse string, want error) {
		t.Helper()
		t.Setenv("FAIL_PAGE", fail)
		t.Setenv("REVERSE", reverse)
		a.refreshRuns(t.Context())
		if a.runs.pending == nil {
			t.Fatal("expected jobs refresh")
		}
		a.acceptRuns(<-a.runs.pending)
		if !errors.Is(a.runs.Err, want) || a.runs.Total() != 250 || a.runs.pending != nil || a.runs.cancel != nil {
			t.Fatalf("jobs=%d error=%v want=%v", a.runs.Total(), a.runs.Err, want)
		}
	}
	refresh("", "", nil)
	a.runs.SetQuery("job:matrix status:failure")
	a.runs.Select(222)
	for _, tc := range []struct {
		fail  string
		want  error
		index int
	}{
		{"no such host", review.ErrGitHubNetwork, 222},
		{"HTTP 503", review.ErrGitHubTemporary, 222},
		{"", nil, 27},
	} {
		refresh(tc.fail, "yes", tc.want)
		if row, ok := a.runs.Selected(); !ok || row.ID != 223 || a.runs.Index != tc.index || a.runs.Parent().ID != 101 || a.runs.Query != "job:matrix status:failure" {
			t.Fatalf("after %q, selected job %d at index %d", tc.fail, row.ID, a.runs.Index)
		}
	}
}

// GitHub returns 30 recent runs at a time. Rotate 500 distinct workflows
// through that window without ever making additional API requests.
func TestActionsWorkflowChurn(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.runs.open = true
	runs := make([]review.RepositoryRun, 30)
	for n := 1; n <= 500; n++ {
		copy(runs[1:], runs[:29])
		runs[0] = review.RepositoryRun{ID: int64(n), WorkflowID: int64(n), Name: fmt.Sprintf("workflow-%d", n), Branch: "main", Status: "completed", Conclusion: "failure"}
		a.acceptRuns(actionsview.Result{Runs: runs[:min(n, 30)]})
		if n > 30 && (n-1)%30 == 0 {
			if !a.runs.Missing {
				t.Fatalf("silently switched after eviction at %d", n)
			}
			a.runs.Select(0)
		}
		want := int64(1 + (n-1)/30*30)
		if row, ok := a.runs.Selected(); !ok || row.ID != want || row.WorkflowID != want || a.runs.Total() != min(n, 30) {
			t.Fatalf("at %d: selected %+v", n, row)
		}
		if n%30 == 0 {
			a.frame()
		}
	}
}
