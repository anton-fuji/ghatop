package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestCheckLinesPrioritizeFailuresAndShowNeeds(t *testing.T) {
	view := review.DefaultView()
	view.Locale = "en"
	a := app{Options: Options{View: view}}
	workflow := review.Workflow{Jobs: []review.Job{
		{ID: "lint", Name: "Lint", State: review.Passing},
		{ID: "publish", Name: "Publish", State: review.Passing, Outcome: "SKIPPED", Needs: []string{"build"}},
		{ID: "build", Name: "Build", State: review.Failing, Needs: []string{"lint"}},
	}}
	lines := a.checkLines(workflow, 60)
	if got, want := lines[0].text, "1 failed  /  1 passed  /  1 skipped"; got != want {
		t.Fatalf("summary = %q, want %q", got, want)
	}
	if got := lines[1]; got.mark != review.Failing || got.text != "Build  ← Lint" {
		t.Fatalf("first check = %+v, want failed Build and its dependency", got)
	}
	if got := lines[2]; got.outcome != "SKIPPED" || got.text != "Publish  ← Build" {
		t.Fatalf("second check = %+v, want skipped Publish and its dependency", got)
	}
	if got := workflow.Jobs[0].ID; got != "lint" {
		t.Fatalf("display order mutated graph input, first job = %q", got)
	}
	compact := a.checkLines(workflow, 12)
	if got := compact[0].text; !strings.Contains(got, "×1") || !strings.Contains(got, "−1") || !strings.Contains(got, "✓1") {
		t.Fatalf("compact summary = %q, want distinct results", got)
	}
	for _, line := range compact {
		if !line.job && screen.TextWidth(line.text) > 12 {
			t.Fatalf("compact context line exceeds the available width: %q", line.text)
		}
	}
}

func TestBoothUsesTwoLeadLinesEvenWithLongJobNames(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}}
	workflow := review.Workflow{Jobs: []review.Job{
		{ID: "build", Name: "project-long-name / integration", State: review.Failing},
		{ID: "release", Name: "project-long-name / report", State: review.Passing, Outcome: "SKIPPED", Needs: []string{"build"}},
	}}
	lines := a.boothLines(workflow, 22)
	if got := lines[0].text; !strings.HasPrefix(got, "× ") || !strings.HasSuffix(got, "integration") {
		t.Fatalf("first lead = %q", got)
	}
	if got := lines[1].text; !strings.HasPrefix(got, "− ") || !strings.HasSuffix(got, "report") {
		t.Fatalf("second lead = %q", got)
	}
	var prose []string
	for _, line := range lines[2:] {
		prose = append(prose, line.text)
	}
	if got := strings.Join(prose, " "); !strings.Contains(got, "integration") || !strings.Contains(got, "report") {
		t.Fatalf("full commentary is missing from the scrollable body: %q", got)
	}
}

func TestWorkflowLayoutBranchesAndMerges(t *testing.T) {
	jobs := []review.Job{
		{ID: "prepare"},
		{ID: "build", Needs: []string{"prepare"}},
		{ID: "test", Needs: []string{"prepare"}},
		{ID: "publish", Needs: []string{"build", "test"}},
	}
	layout, ok := layoutWorkflow(jobs, 90)
	if !ok {
		t.Fatal("wide terminal should use the graph")
	}
	if layout.pos["prepare"].x >= layout.pos["build"].x ||
		layout.pos["build"].x != layout.pos["test"].x ||
		layout.pos["build"].y == layout.pos["test"].y ||
		layout.pos["test"].x >= layout.pos["publish"].x ||
		len(layout.arrows) != 3 {
		t.Fatalf("unexpected positions or arrows: %+v", layout)
	}
	if _, ok := layoutWorkflow(jobs, 24); ok {
		t.Fatal("narrow terminal should use the compact dependency list")
	}
	jobs[0].Needs = []string{"publish"}
	if _, ok := layoutWorkflow(jobs, 90); ok {
		t.Fatal("cyclic graph should use the compact dependency list")
	}
}

func TestCommentaryOnlyCallsOutActualDependency(t *testing.T) {
	view := review.DefaultView()
	view.Locale = "en"
	a := app{Options: Options{View: view}}
	jobs := []review.Job{
		{ID: "build", Name: "Build", State: review.Failing},
		{ID: "release", Name: "Release", State: review.Passing, Outcome: "SKIPPED"},
	}
	workflow := review.Workflow{Jobs: jobs}
	if text := a.commentary(workflow); text != "Red flag at Build. That's the replay to watch." {
		t.Fatalf("unrelated skipped job was included: %q", text)
	}
	jobs[1].Needs = []string{"build"}
	if text := a.commentary(workflow); text != "Red flag at Build. Next leg Release was skipped." {
		t.Fatalf("actual dependency was omitted: %q", text)
	}
}
