package reviewui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestRunLogExplicitDelivery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	adapter := filepath.Join(dir, "adapter")
	output := filepath.Join(dir, "reports")
	t.Setenv("OUTPUT", output)
	if err := os.WriteFile(adapter, []byte("#!/bin/sh\ncat >> \"$OUTPUT\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	a := linkApp(t)
	a.AgentCommand = adapter
	if err := a.openCIState(); err != nil {
		t.Fatal(err)
	}
	defer a.notifications.Close()
	a.prReplaced = true // An unrelated PR disappearing must not block a run log.
	a.openRunLog(review.Check{RunID: 103, JobID: 251, Name: "test (macOS)", Workflow: "Build", State: review.Failing, Outcome: "failure"})
	key := a.jobLog.key()
	results := make(chan deliveryResult, 2)
	send := func(keys string) {
		for _, k := range keys {
			a.handleKey(t.Context(), k, nil, results)
		}
	}
	for _, stage := range []string{"loading", "error"} {
		if stage == "error" {
			a.pages[key] = pageData{err: errors.New("run mismatch")}
		}
		send(" c")
		if a.canSendRunLog() || a.failureSnapshot() != "" || len(a.selectedFailures()) != 0 {
			t.Fatal(stage)
		}
	}
	a.pages[key] = pageData{log: review.JobLog{FailedStep: "run tests", Lines: []string{"private log"}}}
	if !a.canSendRunLog() || !strings.Contains(a.failureSnapshot(), "run tests") {
		t.Fatal(a.failureSnapshot())
	}
	for i, keys := range []string{" c", ":ci-send\r"} {
		send(keys)
		select {
		case result := <-results:
			if result.Err != nil {
				t.Fatal(result.Err)
			}
			a.finishRoute(result)
		case <-time.After(3 * time.Second):
			t.Fatal("missing delivery", keys, a.status, a.ciStatus)
		}
		raw, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if len(lines) != i+1 || strings.Contains(string(raw), "private log") {
			t.Fatal(string(raw))
		}
		var report struct {
			Repo     string
			Failures []map[string]any
		}
		if err := json.Unmarshal([]byte(lines[i]), &report); err != nil || report.Repo != "team/project" || len(report.Failures) != 1 {
			t.Fatal(err, report)
		}
		f := report.Failures[0]
		if f["pr"] != nil || f["run_id"] != 103.0 || f["job_id"] != 251.0 || f["failed_step"] != "run tests" || f["url"] != "https://github.com/team/project/actions/runs/103/job/251" {
			t.Fatal(f)
		}
	}
}

func TestRunLogAutoKeepsClipboardOnly(t *testing.T) {
	a := linkApp(t)
	a.Agent = "auto"
	a.openRunLog(review.Check{RunID: 9, JobID: 10, Name: "lint", State: review.Failing, Outcome: "failure"})
	a.pages[a.jobLog.key()] = pageData{}
	a.manualCI(t.Context(), nil)
	if a.canSendRunLog() || a.failureSnapshot() == "" || !strings.Contains(a.status.en, "destination") {
		t.Fatal(a.status)
	}
}

func TestRunLogRequiresJobAndRunIDs(t *testing.T) {
	a := linkApp(t)
	a.Agent = "explicit"
	for _, ids := range [][2]int64{{0, 1}, {1, 0}, {-1, 2}, {2, -1}} {
		a.openRunLog(review.Check{RunID: ids[0], JobID: ids[1], Name: "lint", State: review.Failing, Outcome: "failure"})
		a.pages[a.jobLog.key()] = pageData{log: review.JobLog{FailedStep: "lint"}}
		if a.canSendRunLog() || a.failureSnapshot() != "" || len(a.selectedFailures()) > 0 {
			t.Fatal(ids)
		}
		a.manualCI(t.Context(), nil)
		if a.status == (message{}) {
			t.Fatal("missing feedback", ids)
		}
	}
}

func TestRunLogRequiresVerifiedFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	marker := filepath.Join(dir, "read-log")
	t.Setenv("LOG_MARKER", marker)
	const gh = `#!/bin/sh
case "$2" in
 */jobs/251) echo "$JOB" ;;
 */jobs/251/logs) echo read > "$LOG_MARKER"; echo '##[error] failed' ;;
 *) exit 64 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	a := linkApp(t)
	a.openRunLog(review.Check{RunID: 103, JobID: 251, Name: "test", State: review.Failing, Outcome: "failure"})
	loadJob := func(metadata string) {
		t.Helper()
		t.Setenv("JOB", metadata)
		key, load := a.pageRequest()
		a.pages[key] = load(t.Context())
	}
	loadJob(`{"id":251,"run_id":103,"status":"in_progress","conclusion":null}`)
	if a.canSendRunLog() || a.failureSnapshot() != "" || len(a.selectedFailures()) != 0 {
		t.Fatal("unconfirmed failure available for sharing")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("read log before verifying failure")
	}
	a.handleJobLogKey('r')
	loadJob(`{"id":251,"run_id":103,"status":"completed","conclusion":"failure"}`)
	if !a.canSendRunLog() || a.failureSnapshot() == "" || len(a.selectedFailures()) != 1 {
		t.Fatal("failed job still blocked after retry")
	}
}

func TestRunLogRefreshResolvesPendingJob(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	const gh = `#!/bin/sh
case "$2" in
 */jobs/251) echo "$JOB" ;;
 */jobs/251/logs) [ "$READY" = true ] || exit 1; echo '##[error] failed' ;;
 *) exit 64 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	a := linkApp(t)
	a.Agent = "explicit"
	initial := review.Check{RunID: 103, JobID: 251, Name: "test", Workflow: "Build", State: review.Pending}
	a.openRunLog(initial)
	refresh := func(metadata string, ready bool) pageData {
		t.Helper()
		t.Setenv("JOB", metadata)
		t.Setenv("READY", strconv.FormatBool(ready))
		a.handleJobLogKey('r')
		key, load := a.pageRequest()
		data := load(t.Context())
		a.finishPage(key, data, time.Now())
		return data
	}
	const failure = `{"id":251,"run_id":103,"status":"completed","conclusion":"failure","steps":[{"name":"Run tests","number":1,"conclusion":"failure"}]}`
	for _, tt := range []struct {
		job            string
		ready, wantErr bool
	}{
		{`{"id":251,"run_id":103,"status":"in_progress","conclusion":null}`, false, true},
		{`{"id":251,"run_id":103,"status":"in_progress","conclusion":"failure"}`, true, false},
		{`{"id":251,"run_id":103,"conclusion":"failure"}`, true, false},
		{`{"id":251,"run_id":104,"status":"completed","conclusion":"failure"}`, true, true},
		{`{"id":252,"run_id":103,"status":"completed","conclusion":"failure"}`, true, true},
		{failure, false, true},
	} {
		data := refresh(tt.job, tt.ready)
		if (data.err != nil) != tt.wantErr || a.jobLog.target().Check != initial || a.canSendRunLog() || a.failureSnapshot() != "" {
			t.Fatalf("unverified job %s: check=%+v err=%v", tt.job, a.jobLog.target().Check, data.err)
		}
	}
	data := refresh(failure, true)
	want := initial
	want.State, want.Outcome = review.Failing, "failure"
	if data.err != nil || !a.canSendRunLog() || !strings.Contains(a.failureSnapshot(), "Run tests") {
		t.Fatalf("verified failure not available: %v %s", data.err, a.failureSnapshot())
	}
	want.URL = "https://github.com/team/project/actions/runs/103/job/251"
	if got := a.selectedFailures(); len(got) != 1 || got[0].Check != want || got[0].FailedStep != "Run tests" {
		t.Fatalf("unexpected report: %+v", got)
	}
	// A later read must still revalidate the same failure before reporting.
	data = refresh(`{"id":251,"run_id":103,"status":"in_progress","conclusion":null}`, true)
	if data.err == nil || a.canSendRunLog() || a.failureSnapshot() != "" {
		t.Fatal("stale failure remained shareable after refresh")
	}
	a.openRunLog(initial)
	data = refresh(`{"id":251,"run_id":103,"status":"completed","conclusion":"success"}`, true)
	if data.err != nil || a.jobLog.target().Check.State != review.Passing || a.canSendRunLog() || a.failureSnapshot() != "" {
		t.Fatal("successful job was mistaken for failure from its log text")
	}
}
