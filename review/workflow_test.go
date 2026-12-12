package review

import (
	"slices"
	"testing"
)

func TestWorkflowNeedsAndMatrixOutcome(t *testing.T) {
	jobs, err := workflowJobs([]byte(`jobs:
  prepare:
    runs-on: ubuntu-latest
  build:
    name: Compile
    needs: prepare
  lint:
    needs: [prepare]
  publish:
    needs: [build, lint]
`))
	if err != nil {
		t.Fatal(err)
	}
	jobs = applyOutcomes(jobs, []Job{
		{Name: "Compile (linux)", State: Passing},
		{Name: "Compile (macos)", State: Failing},
		{Name: "lint", State: Passing, Outcome: "SKIPPED"},
		{ID: "@check:3", Name: "External check", State: Pending},
	})
	if len(jobs) != 5 || jobs[1].State != Failing || jobs[2].Outcome != "SKIPPED" ||
		!slices.Equal(jobs[1].Needs, []string{"prepare"}) ||
		!slices.Equal(jobs[3].Needs, []string{"build", "lint"}) ||
		len(jobs[4].Needs) != 0 {
		t.Fatalf("unexpected jobs: %+v", jobs)
	}
}

func TestWorkflowRunIDMatchesRepo(t *testing.T) {
	if got := actionRunID("Owner/repo", "https://github.com/owner/repo/actions/runs/123/job/42"); got != 123 {
		t.Fatalf("run ID = %d", got)
	}
	if got := actionRunID("owner/repo", "https://github.com/other/repo/actions/runs/123/job/42"); got != 0 {
		t.Fatalf("accepted the wrong repo: %d", got)
	}
}
