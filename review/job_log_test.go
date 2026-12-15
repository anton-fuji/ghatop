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

func TestLongJobLogKeepsLateDiagnostic(t *testing.T) {
	step := jobLogStep{Name: "Run tests", Number: 3}
	raw := "##[group]Run tests\n" + strings.Repeat("test output\n", 3000) + "file.go:24: want 3\n##[error]exit 1\n"
	log := formatJobLog(raw, step, false)
	if len(log.Lines) != maxJobLogLines || !log.Truncated || log.OmittedBefore != 503 || log.OmittedAfter != 0 || log.DownloadLimited || log.StepOnly {
		t.Fatalf("unexpected window of %d lines, omitted %d before, %d after", len(log.Lines), log.OmittedBefore, log.OmittedAfter)
	}
	if log.FailedLine < 1 || log.Lines[log.FailedLine] != "##[error]exit 1" || log.Lines[log.FailedLine-1] != "file.go:24: want 3" {
		t.Fatalf("diagnostic or context lost at %d", log.FailedLine)
	}
}

func TestLongJobLogPrioritizesFailedStepOverCleanup(t *testing.T) {
	step := jobLogStep{Name: "Run tests", StartedAt: time.Date(2026, 1, 1, 0, 0, 3, 0, time.UTC), CompletedAt: time.Date(2026, 1, 1, 0, 0, 5, 0, time.UTC)}
	raw := "2026-01-01T00:00:01Z error: earlier\n2026-01-01T00:00:03Z ##[group]Run tests\n" +
		strings.Repeat("2026-01-01T00:00:04Z test output\n", 3000) +
		"2026-01-01T00:00:04Z --- FAIL: TestX\n2026-01-01T00:00:05Z ##[error]exit 1\n" +
		strings.Repeat("2026-01-01T00:00:06Z cleanup\n", 3000) +
		"2026-01-01T00:00:07Z ##[error]later\n"
	log := formatJobLog(raw, step, false)
	if log.FailedLine < 0 || log.Lines[log.FailedLine] != "--- FAIL: TestX" || !slices.Contains(log.Lines, "##[error]exit 1") {
		t.Fatalf("failed step was not selected at %d", log.FailedLine)
	}
	if log.OmittedBefore <= 0 || log.OmittedAfter <= 0 || log.OmittedBefore+len(log.Lines)+log.OmittedAfter != 6005 || log.OmittedBefore+log.FailedLine != 3002 {
		t.Fatalf("unexpected window and line offset: %d/%d/%d", log.OmittedBefore, log.FailedLine, log.OmittedAfter)
	}
}

func TestLongJobLogKeepsLastOfDistantErrors(t *testing.T) {
	raw := "error: earlier\n" + strings.Repeat("noise\n", 2500) + "fatal: final\n"
	log := formatJobLog(raw, jobLogStep{}, false)
	if log.FailedLine < 0 || log.Lines[log.FailedLine] != "fatal: final" || log.OmittedBefore != 2 {
		t.Fatalf("last failure lost at %d", log.FailedLine)
	}
}

func TestLimitedJobLogRetriesAfterStepHeading(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("LOG", filepath.Join(dir, "job.log"))
	raw := "##[group]Run tests\n" + strings.Repeat(strings.Repeat("x", 1023)+"\n", maxJobLogBytes/1024) + "##[error]failure\n"
	if err := os.WriteFile(os.Getenv("LOG"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	gh := `#!/bin/sh
case "$2" in
*/jobs/99) echo '{"id":99,"run_id":42,"steps":[{"number":2,"name":"Run tests","conclusion":"failure"}]}' ;;
*/jobs/99/logs) exec /bin/cat "$LOG" ;;
*/jobs/99/steps/2/logs) echo '##[error]failure' ;;
*) exit 64 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	log, err := ReadJobLog(t.Context(), View{Source: "github", Repo: "team/repo"}, Check{RunID: 42, JobID: 99})
	if err != nil || !log.Truncated || !log.StepOnly || log.DownloadLimited || log.FailedLine != 0 || !slices.Equal(log.Lines, []string{"##[error]failure"}) {
		t.Fatalf("step fallback: %v, %d lines, failed=%d, stepOnly=%t, limited=%t", err, len(log.Lines), log.FailedLine, log.StepOnly, log.DownloadLimited)
	}
}

func TestRawLogFallbackAndHTTPStatus(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	gh := `#!/bin/sh
if [ "$3" = "--allow-escape-sequences" ]; then
 echo 'unknown flag: --allow-escape-sequences' >&2
 exit 1
fi
if [ "$2" = "jobs/success" ]; then
 echo 'ok'
 exit 0
fi
echo 'gh: HTTP 503 avoid leaking diagnostic' >&2
exit 1
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	if data, limited, err := readRawJobLog(t.Context(), "jobs/success"); err != nil || limited || string(data) != "ok\n" {
		t.Fatalf("fallback: %q %v %v", data, limited, err)
	}
	if _, _, err := readRawJobLog(t.Context(), "jobs/fail"); err == nil || err.Error() != "gh: HTTP 503" {
		t.Fatalf("unexpected HTTP error: %v", err)
	}
}

func TestLongJobLogCompilerDiagnosticWithoutAnnotation(t *testing.T) {
	raw := "##[group]Compile\n" + strings.Repeat("build output\n", 3000) + "src/test.ts(7,15): error TS2345\n"
	log := formatJobLog(raw, jobLogStep{Name: "Compile"}, false)
	if log.FailedLine < 0 || JobLogLocation(log.Lines[log.FailedLine]) != "src/test.ts:7" {
		t.Fatal("lost TypeScript diagnostic")
	}
}

func TestReadJobLogRejectsStaleFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	const gh = `#!/bin/sh
case "$2" in
repos/owner/repo/actions/jobs/500) printf '%s\n' "$METADATA" ;;
*) exit 64 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	view := View{Source: "github", Repo: "owner/repo"}
	check := Check{RunID: 42, JobID: 500, State: Failing, Outcome: "failure"}
	for _, data := range []string{
		`{"id":501,"run_id":42,"conclusion":"failure"}`,
		`{"id":500,"run_id":41,"conclusion":"failure"}`,
		`{"id":500,"run_id":42,"status":"in_progress","conclusion":null}`,
		`{"id":500,"run_id":42,"status":"in_progress","conclusion":"failure"}`,
		`{"id":500,"run_id":42,"status":"completed"}`,
		`{"id":500,"run_id":42,"conclusion":""}`,
		`{"id":500,"run_id":42,"conclusion":"success"}`,
		`{"id":500,"run_id":42,"conclusion":"cancelled"}`,
		`{"id":500,"run_id":42,"conclusion":"skipped"}`,
	} {
		t.Setenv("METADATA", data)
		if _, err := ReadJobLog(t.Context(), view, check); err == nil || !strings.Contains(err.Error(), "no longer matches") {
			t.Fatal(data, err)
		}
	}
}
