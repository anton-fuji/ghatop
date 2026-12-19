package review

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func runFixture(t *testing.T, script string) View {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n[ \"$1\" = api ] || exit 64\n"+script), 0700); err != nil {
		t.Fatal(err)
	}
	view := DefaultView()
	view.Source, view.Repo, view.Scope = "github", "team/project", "all"
	return view
}

func TestRepositoryRunJobs(t *testing.T) {
	view := runFixture(t, `
case "$2" in
 "repos/team/project/actions/runs?per_page=30")
   echo '{"workflow_runs":[{"id":17,"name":"CI","head_branch":"main","status":"completed","conclusion":"failure","created_at":"2026-01-01T01:00:00Z","run_started_at":"2026-01-01T01:00:10Z","updated_at":"2026-01-01T01:01:10Z"}]}' ;;
 "repos/team/project/actions/runs/17/jobs?filter=latest&per_page=100&page=1")
   echo '{"total_count":2,"jobs":[{"id":21,"run_id":17,"name":"\u001b[31mtest (linux)","status":"completed","conclusion":"failure","started_at":"2026-01-01T01:00:11Z","completed_at":"2026-01-01T01:00:17Z"}]}' ;;
 "repos/team/project/actions/runs/17/jobs?filter=latest&per_page=100&page=2")
   echo '{"total_count":2,"jobs":[{"id":22,"run_id":17,"name":"test (macOS)","status":"completed","conclusion":"success"}]}' ;;
 *) exit 64 ;;
esac`)
	runs, err := RecentRuns(t.Context(), view)
	now := time.Date(2026, 1, 1, 1, 3, 0, 0, time.UTC)
	if err != nil || len(runs) != 1 || runs[0].Duration(now) != time.Minute || runs[0].State() != Failing {
		t.Fatalf("runs %+v: %v", runs, err)
	}
	jobs, err := LoadRunJobs(t.Context(), view, runs[0].ID)
	if err != nil || len(jobs) != 2 || jobs[0].Name != "test (linux)" || jobs[0].State() != Failing || jobs[0].Duration(now) != 6*time.Second || jobs[1].ID != 22 || jobs[1].State() != Passing || jobs[1].Duration(now) != 0 {
		t.Fatalf("jobs %+v: %v", jobs, err)
	}
}

func TestActionsDurations(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := start.Add(30 * time.Second)
	for _, tc := range []struct {
		status, conclusion string
		end                time.Time
		want               time.Duration
	}{
		{"in_progress", "", start.Add(time.Second), 30 * time.Second},
		{"waiting", "", now, 0},
		{"queued", "", now, 0},
		{"completed", "failure", time.Time{}, 0},
		{"completed", "success", start.Add(-time.Second), 0},
		{"completed", "skipped", now, 0},
		{"completed", "success", start.Add(10 * time.Second), 10 * time.Second},
	} {
		run := RepositoryRun{Status: tc.status, Conclusion: tc.conclusion, Started: start, Updated: tc.end}
		job := RepositoryJob{Status: tc.status, Conclusion: tc.conclusion, Started: start, Completed: tc.end}
		if run.Duration(now) != tc.want || job.Duration(now) != tc.want {
			t.Errorf("%+v: run %s, job %s", tc, run.Duration(now), job.Duration(now))
		}
	}
}

func TestActionsReadFailures(t *testing.T) {
	for _, tc := range []struct {
		diagnostic string
		want       error
	}{
		{"HTTP 401", ErrGitHubLogin},
		{"HTTP 403", ErrGitHubAccess},
		{"HTTP 404", ErrGitHubRepository},
		{"HTTP 503", ErrGitHubTemporary},
		{"no such host", ErrGitHubNetwork},
	} {
		view := runFixture(t, "echo '"+tc.diagnostic+" token=secret' >&2; exit 1")
		_, runsErr := RecentRuns(t.Context(), view)
		_, jobsErr := LoadRunJobs(t.Context(), view, 17)
		for _, err := range []error{runsErr, jobsErr} {
			if !errors.Is(err, tc.want) || strings.Contains(err.Error(), "secret") {
				t.Errorf("%s: %v", tc.diagnostic, err)
			}
		}
	}
}

func TestActionsIdentity(t *testing.T) {
	for _, response := range []string{`{"workflow_runs":[{"id":0}]}`, `{"workflow_runs":[{"id":9},{"id":9}]}`} {
		view := runFixture(t, "echo '"+response+"'")
		if rows, err := RecentRuns(t.Context(), view); err == nil || len(rows) != 0 {
			t.Errorf("unsafe runs: %+v %v", rows, err)
		}
	}
	for _, response := range []string{`{"jobs":[{"id":1,"run_id":99}]}`, `{"jobs":[{"id":0,"run_id":17}]}`, `{"jobs":[{"id":1,"run_id":17}],"total_count":2}`, `{"jobs":[],"total_count":2}`, `{}`} {
		view := runFixture(t, "echo '"+response+"'")
		if jobs, err := LoadRunJobs(t.Context(), view, 17); err == nil || len(jobs) != 0 {
			t.Errorf("unsafe jobs: %+v %v", jobs, err)
		}
	}
}

func TestRunIdentityLabels(t *testing.T) {
	view := runFixture(t, `
run='{"id":17,"run_number":182,"name":"CI","display_title":"Fix: \u001b[31munsafe\u001b[0m","head_sha":"a34f812bc"}'
case "$2" in
 "repos/team/project/actions/runs?per_page=30") printf '{"workflow_runs":[%s]}' "$run";;
 "repos/team/project/actions/runs/17") printf '%s' "$run";;
 *) exit 64;;
esac`)
	runs, err := RecentRuns(t.Context(), view)
	if err != nil || len(runs) != 1 {
		t.Fatalf("runs %+v: %v", runs, err)
	}
	run, err := LoadRepositoryRun(t.Context(), view, 17)
	if err != nil || runs[0] != run || run.Number != 182 || run.Title != "Fix: unsafe" || run.HeadSHA != "a34f812bc" {
		t.Fatalf("run %+v list %+v: %v", run, runs, err)
	}
}
