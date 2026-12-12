package review

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestReadJobLogChecksRunIdentityAndSanitizesOutput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	gh := `#!/bin/sh
case "$1/$2" in
api/repos/owner/repo/actions/jobs/500)
	printf '%s\n' '{"id":500,"run_id":42,"steps":[{"number":2,"name":"Run tests","conclusion":"failure","started_at":"2026-01-01T00:00:03Z","completed_at":"2026-01-01T00:00:05Z"}]}'
	;;
api/repos/owner/repo/actions/jobs/500/logs)
	[ "$3" = "--allow-escape-sequences" ] || exit 64
	printf '2026-01-01T00:00:02Z setup\n2026-01-01T00:00:03Z ##[group]Run tests\n2026-01-01T00:00:04Z \033[31mfailed\033[0m\tmessage\033]52;c;a\007\n'
	;;
*) exit 64 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	view := View{Source: "github", Repo: "owner/repo"}
	check := Check{RunID: 42, JobID: 500}
	log, err := ReadJobLog(t.Context(), view, check)
	want := []string{"setup", "##[group]Run tests", "failed    message"}
	if err != nil || log.FailedStep != "Run tests" || log.FailedLine != 1 || !slices.Equal(log.Lines, want) {
		t.Fatalf("unexpected job log: %+v, %v", log, err)
	}
	check.RunID++
	if _, err := ReadJobLog(t.Context(), view, check); err == nil || !strings.Contains(err.Error(), "no longer matches") {
		t.Fatalf("expected mismatched run to be rejected, got %v", err)
	}
}

func TestFormatJobLogKeepsFailureInBoundedWindow(t *testing.T) {
	failed := jobLogStep{
		Name:        "Run tests",
		StartedAt:   time.Date(2026, 1, 1, 0, 0, 3, 0, time.UTC),
		CompletedAt: time.Date(2026, 1, 1, 0, 0, 5, 0, time.UTC),
	}
	raw := strings.Repeat("setup\n", maxJobLogLines) +
		"2026-01-01T00:00:03Z started\n" + strings.Repeat("cleanup\n", 2*maxJobLogLines)
	log := formatJobLog(raw, failed, false)
	if !log.Truncated || len(log.Lines) != maxJobLogLines ||
		log.FailedLine < 0 || log.Lines[log.FailedLine] != "started" {
		t.Fatalf("failure lost from bounded window: lines %d, failed %d, truncated %t",
			len(log.Lines), log.FailedLine, log.Truncated)
	}
}

func TestWorkflowJobsPreserveConcreteMatrixChecks(t *testing.T) {
	checks := []Check{
		{Name: "test (linux)", State: Failing, RunID: 42, JobID: 10},
		{Name: "test (windows)", State: Passing, RunID: 42, JobID: 11},
		{Name: "unmatched", State: Failing, RunID: 42, JobID: 12},
	}
	workflow := (PR{Checks: checks}).WorkflowRuns()[0]
	graph := applyOutcomes([]Job{{ID: "test", Name: "test"}}, workflow.Jobs)
	if len(graph) != 2 || !slices.Equal(graph[0].Checks, checks[:2]) || !slices.Equal(graph[1].Checks, checks[2:]) {
		t.Fatalf("lost concrete job identity: %+v", graph)
	}
}
