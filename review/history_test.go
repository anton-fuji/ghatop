package review

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fakeHistoryGH(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	gh := `#!/bin/sh
[ "$1" = api ] && [ "$3" = --cache ] || exit 65
case "$2" in
"repos/team/project/actions/runs/90")
    [ "$4" = 1m ] || exit 64
    echo '{"id":90,"head_branch":"feat/a&b","head_repository":{"id":23},"workflow_id":11}' ;;
"repos/team/project/actions/workflows/11/runs?branch=feat%2Fa%26b&status=completed&per_page=100")
    [ "$4" = 1m ] || exit 64
    echo '{"workflow_runs":['
    echo '{"id":99,"head_branch":"feat/a&b","head_repository":{"id":24},"workflow_id":11,"status":"completed","run_attempt":2},'
    echo '{"id":98,"head_branch":"other","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":2},'
    echo '{"id":97,"head_branch":"feat/a&b","head_repository":{"id":23},"workflow_id":12,"status":"completed","run_attempt":2},'
    echo '{"id":96,"head_branch":"feat/a&b","head_repository":{"id":23},"workflow_id":11,"status":"queued","run_attempt":2},'
    for id in 81 82 83 90 89 88 87 86 85 84; do
      echo '{"id":'${id}',"head_branch":"feat/a&b","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":2},'
    done
    echo '{"id":90,"head_branch":"feat/a&b","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":2}]}'
    ;;
"repos/team/project/actions/runs/"*"/attempts/2/jobs?per_page=100&page="*)
    [ "$4" = 24h ] || exit 64
    run=${2#*/runs/}; run=${run%%/*}
    [ "$run" -ge 83 ] && [ "$run" -le 90 ] || exit 64
    page=${2##*=}
    ` + script + `
    ;;
*) exit 64;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
}

func loadTestHistory(t *testing.T) (History, error) {
	t.Helper()
	return LoadHistory(t.Context(), View{Source: "github", Repo: "team/project"}, PR{Head: "feat/a&b"}, Workflow{RunID: 90})
}

func TestHistoryScopeCachePagesAndChronology(t *testing.T) {
	fakeHistoryGH(t, `
    case "$page" in
    1) echo '{"total_count":2,"jobs":[{"id":1,"run_id":'${run}',"run_attempt":2,"name":"\u001b[32mtest (linux)","status":"completed","conclusion":"success","created_at":"2026-01-01T00:00:01Z","completed_at":"2026-01-01T00:00:04Z"}]}' ;;
    2) echo '{"total_count":2,"jobs":[{"id":2,"run_id":'${run}',"name":"publish","status":"completed","conclusion":"skipped","completed_at":"2026-01-01T00:00:08Z"}]}' ;;
    *) exit 64 ;;
    esac`)
	h, err := loadTestHistory(t)
	if err != nil || len(h.Runs) != 8 {
		t.Fatalf("%+v, %v", h, err)
	}
	for i, run := range h.Runs {
		if run.ID != int64(i+83) || run.Duration != 7*time.Second || len(run.Jobs) != 2 {
			t.Fatalf("wrong run %+v", run)
		}
		if first := run.Jobs[0]; first.RunID != run.ID || first.Name != "test (linux)" || first.State != Passing || run.Jobs[1].Outcome != "skipped" {
			t.Fatalf("wrong jobs %+v", run.Jobs)
		}
	}
}

func TestHistoryFailures(t *testing.T) {
	for _, tc := range []struct{ script, issue string }{
		{`echo '{"total_count":1,"jobs":[{"id":1,"name":"test","run_id":42,"status":"completed"}]}'`, "match"},
		{`echo '{"total_count":1,"jobs":[{"id":1,"name":"test","run_id":90,"run_attempt":1,"status":"completed"}]}'`, "match"},
		{`echo '{"total_count":2,"jobs":[]}'`, "incomplete"},
		{`echo '{"total_count":2,"jobs":[{"id":1,"name":"test","run_id":90,"status":"completed"}]}'`, "match"},
		{`echo 'HTTP 429 Retry-After: 60' >&2; exit 1`, "rate limited"},
		{`echo 'HTTP 403 token=secret' >&2; exit 1`, "access denied"},
	} {
		fakeHistoryGH(t, tc.script)
		h, err := loadTestHistory(t)
		if err == nil || len(h.Runs) != 0 || !strings.Contains(err.Error(), tc.issue) || strings.Contains(err.Error(), "secret") {
			t.Fatalf("wanted %q, got %+v, %v", tc.issue, h, err)
		}
		if tc.issue == "rate limited" {
			if until, limited := RateLimitReset(err); !limited || !until.After(time.Now()) {
				t.Fatalf("throttle lost: %v", err)
			}
		}
		if tc.issue == "access denied" && !errors.Is(err, ErrGitHubAccess) {
			t.Fatalf("access error lost: %v", err)
		}
	}
}

func TestHistoryDemoAndInvalidSource(t *testing.T) {
	t.Setenv("PATH", "")
	for _, pr := range demoPRs("en") {
		for _, workflow := range pr.WorkflowRuns() {
			h, err := LoadHistory(t.Context(), DefaultView(), pr, workflow)
			if err != nil || len(h.Runs) != 8 {
				t.Fatalf("history: %+v %v", h, err)
			}
			for _, run := range h.Runs {
				if run.Duration <= 0 || len(run.Jobs) != len(workflow.Jobs) {
					t.Fatalf("invalid demo %+v", run)
				}
				for j, job := range run.Jobs {
					if job.State == Pending || job.Name != workflow.Jobs[j].Name {
						t.Fatalf("demo job mismatch %+v", job)
					}
				}
			}
		}
	}
	for _, view := range []View{{Source: "other", Repo: "team/project"}, {Source: "github", Repo: "../repo"}} {
		if _, err := LoadHistory(t.Context(), view, PR{Head: "main"}, Workflow{RunID: 1}); err == nil || !strings.Contains(err.Error(), "requires") {
			t.Fatalf("invalid view accepted: %v", err)
		}
	}
}

func TestLoadRadarRequestsOnePreviousAttemptOnlyOnDemand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	calls := filepath.Join(dir, "calls")
	t.Setenv("CALLS", calls)
	fake := `#!/bin/sh
echo "$2" >> "$CALLS"
case "$2" in
 */actions/runs/90)
 echo '{"id":90,"head_branch":"a","head_repository":{"id":23},"workflow_id":11}' ;;
 */workflows/11/runs\?*)
 echo '{"workflow_runs":[
 {"id":90,"head_branch":"a","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":3,"head_sha":"abcdef"},
 {"id":89,"head_branch":"a","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":1,"head_sha":"abcdef"}]}' ;;
 */runs/90/attempts/3/jobs\?*)
 echo '{"total_count":1,"jobs":[{"id":3,"run_id":90,"run_attempt":3,"name":"tests","status":"completed","conclusion":"success"}]}' ;;
 */runs/90/attempts/2/jobs\?*)
 echo '{"total_count":1,"jobs":[{"id":2,"run_id":90,"run_attempt":2,"name":"tests","status":"completed","conclusion":"failure"}]}' ;;
 */runs/89/attempts/1/jobs\?*)
 echo '{"total_count":1,"jobs":[{"id":1,"run_id":89,"run_attempt":1,"name":"tests","status":"completed","conclusion":"failure"}]}' ;;
 *) exit 64 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	view, pr, workflow := View{Source: "github", Repo: "team/project"}, PR{Head: "a"}, Workflow{RunID: 90}
	h, err := LoadHistory(t.Context(), view, pr, workflow)
	if err != nil || len(h.Runs) != 2 || h.Runs[1].PreviousJobs != nil {
		t.Fatalf("history: %+v %v", h, err)
	}
	r, err := LoadRadar(t.Context(), view, pr, workflow)
	if err != nil || len(r.Runs) != 2 || r.Runs[0].PreviousJobs != nil {
		t.Fatalf("radar: %+v %v", r, err)
	}
	run := r.Runs[1]
	if run.HeadSHA != "abcdef" || run.Attempt != 3 || len(run.Jobs) != 1 || run.Jobs[0].State != Passing || len(run.PreviousJobs) != 1 || run.PreviousJobs[0].State != Failing {
		t.Fatalf("bad attempts: %+v", run)
	}
	list, err := os.ReadFile(calls)
	if err != nil || strings.Count(string(list), "/attempts/2/") != 1 {
		t.Fatalf("unexpected attempts: %s %v", list, err)
	}
}
