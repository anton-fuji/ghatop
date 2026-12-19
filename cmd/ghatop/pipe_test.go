package main

import (
	"os"
	"strings"
	"testing"
)

func TestRunsOnlyFetchMetadata(t *testing.T) {
	calls := jsonFixture(t)
	runs := jsonCommand(t, "runs").Runs
	if len(runs) != 3 || runs[2].RunID != 11 || runs[2].RunNumber != 36 || runs[2].Title != "Fix cache" || runs[2].StartedAt.IsZero() {
		t.Fatal(runs)
	}
	one := jsonCommand(t, "runs", "--run", "11", "--repo", "team/repo").Runs
	if len(one) != 1 || one[0].Jobs != nil || one[0].Title != "Fix cache" {
		t.Fatal(one)
	}
	data, err := os.ReadFile(calls)
	if err != nil || strings.Contains(string(data), "/jobs") || strings.Count(string(data), "api ") != 2 {
		t.Fatalf("extra calls: %v %s", err, data)
	}
}

func TestTextLogs(t *testing.T) {
	calls := jsonFixture(t)
	var out strings.Builder
	logs := func(args ...string) string {
		t.Helper()
		out.Reset()
		if err := runReportCommand(&out, "logs", args); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if got := logs("--failed"); got != "== team/repo / run 11 (CI) / job 101 (テスト) ==\n##[group]Test\n##[error]test.go:8: sample failure\n" {
		t.Fatal(got)
	}
	if got := logs("--failed", "--job", "102"); got != "" {
		t.Fatal(got)
	}
	if got := logs("--run", "11", "--job", "102"); !strings.Contains(got, "job 102 (lint)") || !strings.HasSuffix(got, "sample success\n") {
		t.Fatal(got)
	}
	for _, args := range [][]string{{"--run", "11"}, {"--job", "102", "--run", "10"}, {"--job", "-5"}} {
		out.Reset()
		if err := runReportCommand(&out, "logs", args); err == nil || out.Len() > 0 {
			t.Fatalf("accepted %v", args)
		}
	}
	data, err := os.ReadFile(calls)
	if err != nil || strings.Count(string(data), "/logs") != 2 {
		t.Fatalf("extra calls: %v %s", err, data)
	}
}

func TestTextLogSections(t *testing.T) {
	dir := doctorEnvironment(t)
	t.Setenv("GH_HOST", "")
	doctorFake(t, dir, "gh", `
 case "$2" in
 */runs/11) echo '{"id":11,"name":"CI","conclusion":"failure"}' ;;
 */runs/11/jobs*) echo '{"jobs":[{"id":101,"run_id":11,"name":"test","conclusion":"failure"},{"id":102,"run_id":11,"name":"test","conclusion":"failure"}]}' ;;
 */jobs/101/logs) i=1; while [ "$i" -le 2501 ]; do echo "line $i"; i=$((i+1)); done ;;
 */jobs/102/logs) printf '\033[32mdone\033[0m\n' ;;
 */jobs/101) echo '{"id":101,"run_id":11,"conclusion":"failure"}' ;;
 */jobs/102) echo '{"id":102,"run_id":11,"conclusion":"failure"}' ;;
 *) exit 1 ;;
 esac`)
	var out strings.Builder
	if err := runReportCommand(&out, "logs", []string{"--repo", "team/repo", "--failed", "--run", "11"}); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.HasPrefix(got, "== team/repo / run 11 (CI) / job 101 (test) ==\n[truncated log, starting at line 2]\nline 2\n") ||
		!strings.HasSuffix(got, "line 2501\n== team/repo / run 11 (CI) / job 102 (test) ==\ndone\n") || strings.Contains(got, "\x1b") {
		t.Fatalf("invalid output: %.130q", got)
	}
}
