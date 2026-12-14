package review

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFailureDiffHistoryIdentity(t *testing.T) {
	const name = "test (linux)"
	run := func(id int64, outcome string, names ...string) HistoryRun {
		r := HistoryRun{ID: id}
		for i, n := range names {
			r.Jobs = append(r.Jobs, Check{Name: n, RunID: id, JobID: id*10 + int64(i), Outcome: outcome, State: checkState(outcome)})
		}
		return r
	}
	h := History{Runs: []HistoryRun{
		run(10, "success", name),
		run(11, "success", "test (macOS)", name),
		run(12, "success", name, name),
		run(13, "success", "test (macOS)"),
		run(14, "neutral", name),
		run(15, "skipped", name),
		run(16, "failure", name),
		run(17, "success", name),
	}}
	selected := h.Runs[6].Jobs[0]
	if got, ok := previousSuccess(h, selected); !ok || got.JobID != 111 {
		t.Fatalf("baseline=%+v verified=%v", got, ok)
	}
	h.Runs = h.Runs[2:]
	if got, ok := previousSuccess(h, selected); !ok || got.JobID != 0 {
		t.Fatalf("unexpected match %+v, %v", got, ok)
	}
	for _, invalid := range []HistoryRun{run(18, "failure", name), run(16, "failure", name, name), run(16, "success", name), run(16, "failure", "test (macOS)", name)} {
		h.Runs[4] = invalid
		if _, ok := previousSuccess(h, selected); ok {
			t.Errorf("accepted stale or ambiguous selection: %+v", invalid)
		}
	}
}

func TestDiffJobLines(t *testing.T) {
	for _, tc := range []struct{ old, now, want string }{
		{"a b c d e f g h i j k", "a b c x e f g h i j y k", "@@ -2,5 +2,5 @@\n  b\n  c\n- d\n+ x\n  e\n  f\n@@ -9,3 +9,4 @@\n  i\n  j\n+ y\n  k"},
		{"a b c a", "a b a", "@@ -1,4 +1,3 @@\n  a\n  b\n- c\n  a"},
		{"a b c", "c a b", "@@ -1,3 +1,3 @@\n+ c\n  a\n  b\n- c"},
		{"a b c d e f", "A b c d e F", "@@ -1,6 +1,6 @@\n- a\n+ A\n  b\n  c\n  d\n  e\n- f\n+ F"},
	} {
		old, now := strings.Fields(tc.old), strings.Fields(tc.now)
		got, err := diffJobLines(t.Context(), old, now)
		if err != nil || strings.Join(got, "\n") != tc.want {
			t.Errorf("got %q (%v), want %q", got, err, tc.want)
		}
	}
	got, err := diffJobLines(t.Context(), []string{"2026-01-01T12:00:01Z setup"}, []string{"2026-02-03T09:00:00.123Z setup"})
	if err != nil || len(got) != 0 {
		t.Fatalf("timestamp-only change: %q (%v)", got, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := diffJobLines(ctx, []string{"a"}, []string{"b"}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestFailureDiffDemo(t *testing.T) {
	t.Setenv("PATH", "")
	for _, lang := range []string{"ja", "en"} {
		pr := demoPRs(lang)[0]
		view := View{Source: "demo", Locale: lang}
		wf := pr.WorkflowRuns()[0]
		check := pr.Checks[0]
		log := demoJobLog(check)
		log.Truncated = true
		got, err := LoadFailureDiff(t.Context(), view, pr, wf, check, log)
		if err != nil || got.BaselineRunID != 7 || got.FailedStep != "✓ 7 → × 8" || !got.Truncated || !slices.Contains(got.Lines, "+     filters_test.go:24: got 3 results, want 2") {
			t.Fatalf("demo diff %+v (%v)", got, err)
		}
		if _, err := LoadFailureDiff(t.Context(), view, pr, wf, pr.Checks[1], log); err == nil || (lang == "ja") != strings.Contains(err.Error(), "失敗") {
			t.Fatalf("non-failing log: %v", err)
		}
	}
}

func TestFailureDiffGitHubReadsOnlyVerifiedBaseline(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	gh := `#!/bin/sh
echo "$2" >> "$0.requests"
case "$2" in
 */runs/90) echo '{"id":90,"head_branch":"test","head_repository":{"id":23},"workflow_id":11}' ;;
 */workflows/11/runs*) echo '{"workflow_runs":[
{"id":90,"head_branch":"test","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":1},
{"id":89,"head_branch":"test","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":1}]}' ;;
 */runs/90/attempts/1/jobs*) echo '{"total_count":1,"jobs":[{"id":901,"run_id":90,"name":"go","status":"completed","conclusion":"failure"}]}' ;;
 */runs/89/attempts/1/jobs*) echo '{"total_count":1,"jobs":[{"id":891,"run_id":89,"name":"go","status":"completed","conclusion":"success"}]}' ;;
 */jobs/891) echo '{"id":891,"run_id":89}' ;;
 */jobs/891/logs) echo "2026-01-01T00:00:00Z setup"; echo PASS ;;
 *) exit 64 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	pr := PR{Head: "test"}
	wf := Workflow{RunID: 90}
	view := View{Source: "github", Repo: "team/project"}
	check := Check{Name: "go", RunID: 90, JobID: 901, State: Failing}
	current := JobLog{Lines: []string{"setup", "FAIL"}}
	got, err := LoadFailureDiff(t.Context(), view, pr, wf, check, current)
	if err != nil || got.BaselineRunID != 89 || got.BaselineJobID != 891 || !slices.Equal(got.Lines, []string{"@@ -1,2 +1,2 @@", "  setup", "- PASS", "+ FAIL"}) {
		t.Fatalf("diff %+v, %v", got, err)
	}
	check.JobID = 902
	if _, err := LoadFailureDiff(t.Context(), view, pr, wf, check, current); err == nil {
		t.Fatal("accepted stale job")
	}
	requests, err := os.ReadFile(filepath.Join(dir, "gh.requests"))
	if err != nil || strings.Count(string(requests), "/logs") != 1 || strings.Contains(string(requests), "/jobs/90") {
		t.Fatalf("requests %s, %v", requests, err)
	}
}
