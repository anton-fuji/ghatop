package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func jsonFixture(t *testing.T) string {
	t.Helper()
	dir := doctorEnvironment(t)
	t.Setenv("GH_HOST", "")
	doctorFake(t, dir, "git", `echo git >> "$DOCTOR_FIXTURE/calls"
 echo 'git@github.com:team/repo.git'`)
	doctorFake(t, dir, "gh", `
 echo "$*" >> "$DOCTOR_FIXTURE/calls"
 [ "$GH_PROMPT_DISABLED" = 1 ] && [ "$1" = api ] && [ "$#" -le 3 ] || exit 1
 run='{"id":11,"workflow_id":7,"name":"CI","run_number":36,"display_title":"Fix cache","run_started_at":"2026-04-04T12:00:00Z","updated_at":"2026-04-04T12:01:00Z","head_branch":"main","head_sha":"deadbeef","event":"push","run_attempt":2,"status":"completed","conclusion":"failure"}'
 failed='{"id":101,"run_id":11,"run_attempt":2,"name":"テスト","status":"completed","conclusion":"failure","steps":[{"name":"Test","number":1,"conclusion":"failure"}]}'
 passed='{"id":102,"run_id":11,"run_attempt":2,"name":"lint","status":"completed","conclusion":"success"}'
 case "$2" in
 "repos/team/repo/actions/runs?per_page=30") echo '{"workflow_runs":[{"id":12,"conclusion":"success"},{"id":13,"conclusion":"cancelled"},'"$run"']}' ;;
 repos/team/repo/actions/runs/11) echo "$run" ;;
 "repos/team/repo/actions/runs/11/jobs?filter=latest&per_page=100&page=1") echo '{"total_count":2,"jobs":['"$passed,$failed"']}' ;;
 repos/team/repo/actions/jobs/101) echo "$failed" ;;
 repos/team/repo/actions/jobs/102) echo "$passed" ;;
 repos/team/repo/actions/jobs/101/logs) printf '##[group]Test\n##[error]test.go:8: sample failure\n' ;;
 repos/team/repo/actions/jobs/102/logs) echo 'sample success' ;;
 *) echo 'gh: private token (HTTP 403)' >&2; exit 1 ;;
 esac`)
	return filepath.Join(dir, "calls")
}

func jsonCommand(t *testing.T, cmd string, args ...string) actionsReport {
	t.Helper()
	var out strings.Builder
	if err := runReportCommand(&out, cmd, append([]string{"--json"}, args...)); err != nil {
		t.Fatal(err)
	}
	var result actionsReport
	if err := json.Unmarshal([]byte(out.String()), &result); err != nil || result.SchemaVersion != 1 || result.Command != cmd || result.Repo != "team/repo" || result.Runs == nil {
		t.Fatalf("invalid report: %v %s", err, out.String())
	}
	return result
}

func TestJSONNoLogsWithoutOptIn(t *testing.T) {
	path := jsonFixture(t)
	status := jsonCommand(t, "status")
	if len(status.Runs) != 3 || status.Runs[2].Jobs != nil || status.Runs[2].WorkflowID != 7 || status.Runs[2].HeadSHA != "deadbeef" || status.Runs[2].Attempt != 2 {
		t.Fatal(status)
	}
	one := jsonCommand(t, "status", "--repo", "team/repo", "--run", "11")
	if len(one.Runs) != 1 || one.Runs[0].Jobs == nil || len(one.Runs[0].Jobs) != 2 {
		t.Fatal(one)
	}
	failures := jsonCommand(t, "failures", "--repo", "team/repo")
	if len(failures.Runs) != 1 || failures.Runs[0].RunID != 11 || len(failures.Runs[0].Jobs) != 1 {
		t.Fatal(failures)
	}
	job := failures.Runs[0].Jobs[0]
	if job.Log != nil || job.Name != "テスト" || job.JobID != 101 || job.URL != "https://github.com/team/repo/actions/runs/11/job/101" {
		t.Fatal(job)
	}
	calls, err := os.ReadFile(path)
	if err != nil || strings.Count(string(calls), "git\n") != 1 || strings.Contains(string(calls), "actions/jobs/") {
		t.Fatalf("unexpected metadata read: %v %s", err, calls)
	}
}

func TestJSONExplicitLogs(t *testing.T) {
	path := jsonFixture(t)
	report := jsonCommand(t, "logs", "--failed")
	jobs := report.Runs[0].Jobs
	if len(jobs) != 1 || jobs[0].JobID != 101 || jobs[0].Log == nil {
		t.Fatal(report)
	}
	log := jobs[0].Log
	if log.FailedStep != "Test" || log.Location != "test.go:8" || log.FirstLine != 1 || len(log.Lines) != 2 || !strings.Contains(log.Lines[1], "sample failure") || report.Truncated {
		t.Fatal(log)
	}
	if got := jsonCommand(t, "logs", "--failed", "--job", "102"); len(got.Runs) != 0 {
		t.Fatal("matched passing job with --failed")
	}
	one := jsonCommand(t, "logs", "--job", "102", "--run", "11")
	if job := one.Runs[0].Jobs[0]; job.JobID != 102 || job.Log.Lines[0] != "sample success" {
		t.Fatal(job)
	}
	var out strings.Builder
	if err := runReportCommand(&out, "logs", []string{"--json", "--job", "101", "--run", "12"}); err == nil || out.Len() != 0 {
		t.Fatal("mismatched job returned logs")
	}
	calls, err := os.ReadFile(path)
	if err != nil || strings.Count(string(calls), "/logs") != 2 {
		t.Fatalf("log calls: %v %s", err, calls)
	}
}

func TestJSONValidation(t *testing.T) {
	path := jsonFixture(t)
	for _, args := range [][]string{
		{"logs", "--json"}, {"logs", "--json", "--run", "11"}, {"logs", "--json", "--job", "0"},
		{"status", "--json=false"}, {"failures", "--json", "--repo="}, {"status", "--json", "--run", "-1"},
		{"status", "--json", "--repo", "../../../secret"}, {"failures", "--json", "stray"},
	} {
		var out strings.Builder
		if err := runReportCommand(&out, args[0], args[1:]); err == nil || out.Len() != 0 {
			t.Fatalf("accepted %v", args)
		}
	}
	var out strings.Builder
	if err := runReportCommand(&out, "logs", []string{"--help"}); err != nil || !strings.Contains(out.String(), "--failed") {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("invalid arguments or help invoked git/gh")
	}
	out.Reset()
	if err := runReportCommand(&out, "status", []string{"--json", "--run", "77"}); err == nil || strings.Contains(err.Error(), "private token") || out.Len() != 0 {
		t.Fatal("github error leaked to report")
	}
}

func TestJSONExcerptBounded(t *testing.T) {
	for _, line := range []string{"a", strings.Repeat("a", 4096)} {
		log := review.JobLog{FailedLine: 0, OmittedBefore: 500, Truncated: true}
		for i := 0; i < 125; i++ {
			log.Lines = append(log.Lines, line)
		}
		log.Lines[100] = "##[error] bad"
		got := logExcerpt(log)
		if !got.Truncated || len(got.Lines) > jsonLineLimit || len(strings.Join(got.Lines, "\n")) > jsonLogBytes || got.Lines[601-got.FirstLine] != "##[error] bad" {
			t.Fatalf("lost failure at %d", got.FirstLine)
		}
	}
}

func TestJSONJobLimit(t *testing.T) {
	dir := doctorEnvironment(t)
	t.Setenv("GH_HOST", "")
	var jobs []string
	for i := 1; i <= jsonJobLimit+1; i++ {
		jobs = append(jobs, fmt.Sprintf(`{"id":%d,"run_id":11,"conclusion":"failure"}`, i))
	}
	doctorFake(t, dir, "gh", `
 case "$2" in
 */runs/11) echo '{"id":11,"conclusion":"failure"}' ;;
 */runs/11/jobs*) echo '{"total_count":101,"jobs":[`+strings.Join(jobs, ",")+`]}' ;;
 */jobs/*/logs) echo 'sample' ;;
 */jobs/*) echo '{"id":'"${2##*/}"',"run_id":11,"status":"completed","conclusion":"failure"}' ;;
 *) exit 1 ;;
 esac`)
	for _, cmd := range []string{"failures", "logs"} {
		args := []string{"--repo", "team/repo", "--run", "11"}
		want := jsonJobLimit
		if cmd == "logs" {
			args = append(args, "--failed")
			want = jsonLogLimit
		}
		report := jsonCommand(t, cmd, args...)
		if !report.Truncated || len(report.Runs[0].Jobs) != want {
			t.Fatal(report)
		}
	}
}

func TestJSONInProgressFailures(t *testing.T) {
	for _, tc := range []struct {
		command string
		args    []string
		calls   int
	}{
		{"failures", nil, 3},
		{"failures", []string{"--run", "11"}, 2},
		{"logs", []string{"--failed"}, 5},
	} {
		t.Run(tc.command+strings.Join(tc.args, ""), func(t *testing.T) {
			dir := doctorEnvironment(t)
			t.Setenv("GH_HOST", "")
			doctorFake(t, dir, "gh", `
echo "$2" >> "$DOCTOR_FIXTURE/calls"
run='{"id":11,"status":"in_progress","conclusion":null}'
failed='{"id":101,"run_id":11,"name":"test","status":"completed","conclusion":"failure"}'
case "$2" in
 */runs\?per_page=30) echo '{"workflow_runs":[{"id":12,"status":"in_progress"},{"id":13,"status":"queued"},{"id":14,"status":"completed","conclusion":"success"},'"$run"']}' ;;
 */runs/11) echo "$run" ;;
 */runs/11/jobs\?*) echo '{"total_count":2,"jobs":[{"id":102,"run_id":11,"status":"in_progress"},'"$failed"']}' ;;
 */runs/12/jobs\?*) echo '{"total_count":1,"jobs":[{"id":103,"run_id":12,"status":"completed","conclusion":"success"}]}' ;;
 */jobs/101) echo "$failed" ;;
 */jobs/101/logs) echo 'test failed' ;;
 *) exit 1 ;;
esac`)
			report := jsonCommand(t, tc.command, append([]string{"--repo", "team/repo"}, tc.args...)...)
			if len(report.Runs) != 1 || report.Truncated {
				t.Fatal(report)
			}
			run := report.Runs[0]
			if run.RunID != 11 || run.Status != "in_progress" || run.Conclusion != "" || len(run.Jobs) != 1 || run.Jobs[0].JobID != 101 || (run.Jobs[0].Log != nil) != (tc.command == "logs") {
				t.Fatal(run)
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil || strings.Count(string(calls), "\n") != tc.calls {
				t.Fatalf("unexpected reads: %v %s", err, calls)
			}
		})
	}
}
