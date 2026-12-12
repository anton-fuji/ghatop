package review

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLoadReplayGitHubPages(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	gh := `#!/bin/sh
[ "$1" = api ] || exit 64
case "$2" in
"repos/team/project/actions/runs/7/jobs?filter=latest&per_page=100&page=1")
 printf '%s\n' '{"total_count":3,"jobs":[
  {"id":101,"run_id":7,"run_attempt":2,"name":"test (linux)","status":"completed","conclusion":"failure","created_at":"2026-01-02T12:00:00Z","started_at":"2026-01-02T12:00:02Z","completed_at":"2026-01-02T12:00:16Z"},
  {"id":102,"run_id":7,"run_attempt":2,"name":"test (macOS)","status":"completed","conclusion":"success","started_at":"2026-01-02T12:00:04Z","completed_at":"2026-01-02T12:00:07Z"}]}'
 ;;
"repos/team/project/actions/runs/7/jobs?filter=latest&per_page=100&page=2")
 printf '%s\n' '{"total_count":3,"jobs":[{"id":103,"run_id":7,"run_attempt":2,"name":"\u001b[31mpublish","status":"completed","conclusion":"skipped","started_at":null,"completed_at":"2026-01-02T12:00:16Z"}]}'
 ;;
"repos/team/project/actions/runs/8/jobs?filter=latest&per_page=100&page=1")
 printf '%s\n' '{"total_count":1,"jobs":[{"id":104,"run_id":7}]}'
 ;;
*) exit 64 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	v := View{Source: "github", Repo: "team/project"}
	replay, err := LoadReplay(t.Context(), v, Workflow{RunID: 7})
	if err != nil {
		t.Fatal(err)
	}
	want := []ReplayJob{
		{Name: "test (linux)", Start: 2 * time.Second, End: 16 * time.Second, Started: true, Finished: true, State: Failing, Outcome: "failure"},
		{Name: "test (macOS)", Start: 4 * time.Second, End: 7 * time.Second, Started: true, Finished: true, State: Passing, Outcome: "success"},
		{Name: "publish", Start: 16 * time.Second, End: 16 * time.Second, Finished: true, State: Passing, Outcome: "skipped"},
	}
	if replay.Duration != 16*time.Second || !slices.Equal(replay.Jobs, want) {
		t.Fatalf("unexpected replay %+v", replay)
	}
	if _, err := LoadReplay(t.Context(), v, Workflow{RunID: 8}); err == nil || !strings.Contains(err.Error(), "selected run") {
		t.Fatalf("expected run mismatch, got %v", err)
	}
}

func TestReplayRunningAndUntimedJobs(t *testing.T) {
	base := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	snapshot := replaySnapshot([]actionsReplayJob{
		{Name: "old", Attempt: 1, Started: base.Add(-time.Hour), Conclusion: "failure"},
		{Name: "running", Attempt: 2, Status: "in_progress", Started: base.Add(3 * time.Second), Created: base},
		{Name: "queued", Attempt: 2, Status: "queued", Created: base},
		{Name: "no start", Attempt: 2, Conclusion: "cancelled", Completed: base.Add(7 * time.Second)},
		{Name: "unknown", Attempt: 2, Conclusion: "success"},
	}, base.Add(12*time.Second))
	if len(snapshot.Jobs) != 4 || snapshot.Duration != 12*time.Second {
		t.Fatalf("incorrect attempt or duration: %+v", snapshot)
	}
	run, queued, cancelled, unknown := snapshot.Jobs[0], snapshot.Jobs[1], snapshot.Jobs[2], snapshot.Jobs[3]
	if run.Start != 3*time.Second || run.End != snapshot.Duration || !run.Started || run.Finished || run.State != Pending {
		t.Fatalf("running: %+v", run)
	}
	if queued.Started || queued.Finished || queued.State != Pending {
		t.Fatalf("queued: %+v", queued)
	}
	if cancelled.Started || !cancelled.Finished || cancelled.End != 7*time.Second || cancelled.End != cancelled.Start {
		t.Fatalf("cancelled: %+v", cancelled)
	}
	if unknown.Started || !unknown.Finished || unknown.Start != unknown.End {
		t.Fatalf("unknown timing: %+v", unknown)
	}
	if got := replaySnapshot([]actionsReplayJob{{Status: "queued"}}, time.Now()); got.Duration != 0 {
		t.Fatal("missing timestamps fabricated a duration")
	}
}

func TestDemoReplayMatchesWorkflow(t *testing.T) {
	t.Setenv("PATH", "")
	for _, pr := range demoPRs("ja") {
		for _, run := range pr.WorkflowRuns() {
			r, err := LoadReplay(t.Context(), DefaultView(), run)
			if err != nil || r.Duration <= 0 || len(r.Jobs) != len(run.Jobs) {
				t.Fatalf("demo replay: %+v, %v", r, err)
			}
			ends := map[string]time.Duration{}
			for i, job := range run.Jobs {
				item := r.Jobs[i]
				if item.Name != job.Name || item.State != job.State || item.End > r.Duration {
					t.Fatalf("job mismatch %+v vs %+v", item, job)
				}
				for _, dep := range job.Needs {
					if item.Start < ends[dep] {
						t.Fatalf("%s starts before %s ends", job.ID, dep)
					}
				}
				if item.Outcome == "skipped" && (item.Started || item.Start != item.End) {
					t.Fatalf("skipped job has runtime %+v", item)
				}
				ends[job.ID] = item.End
			}
		}
	}
}

func TestLoadReplayUnusableInput(t *testing.T) {
	t.Setenv("PATH", "")
	for _, v := range []View{{Source: "github", Repo: "team/../project"}, {Source: "other", Repo: "team/project"}} {
		_, err := LoadReplay(t.Context(), v, Workflow{RunID: 1})
		if err == nil || !strings.Contains(err.Error(), "requires") {
			t.Fatalf("unexpected invalid view error %v", err)
		}
	}
	_, err := LoadReplay(t.Context(), View{Source: "github", Repo: "team/project"}, Workflow{})
	if err == nil || !strings.Contains(err.Error(), "requires") {
		t.Fatalf("unexpected invalid run error %v", err)
	}
	_, err = LoadReplay(t.Context(), View{Source: "github", Repo: "team/project"}, Workflow{RunID: 1})
	if err == nil || !strings.Contains(err.Error(), "read Actions jobs") {
		t.Fatalf("unexpected missing gh error %v", err)
	}
}

func TestReplayDuplicateNamesAndIncompleteTimes(t *testing.T) {
	base := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	r := replaySnapshot([]actionsReplayJob{
		{ID: 123, Name: "tests", Started: base, Conclusion: "success"},
		{ID: 456, Name: "tests", Started: base.Add(4 * time.Second), Completed: base.Add(3 * time.Second), Conclusion: "failure"},
	}, base.Add(10*time.Second))
	for i, name := range []string{"tests #123", "tests #456"} {
		job := r.Jobs[i]
		if job.Name != name || !job.Finished || job.Started || job.Start != job.End {
			t.Fatalf("invalid timing or missing matrix identity: %+v", job)
		}
	}
}
