package reviewui

import (
	"bytes"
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
	layout, ok := layoutWorkflow(jobs, 90, 20)
	if !ok {
		t.Fatal("wide terminal should use the graph")
	}
	if layout.pos["prepare"].x >= layout.pos["build"].x ||
		layout.pos["build"].x != layout.pos["test"].x ||
		layout.pos["build"].y == layout.pos["test"].y ||
		layout.pos["test"].x >= layout.pos["publish"].x ||
		len(layout.arrows) != 3 || !layout.framed || len(layout.stages) != 3 {
		t.Fatalf("unexpected positions or arrows: %+v", layout)
	}
	if flat, ok := layoutWorkflow(jobs, 90, 6); !ok || flat.framed || flat.height >= layout.height {
		t.Fatalf("short viewport must retain a denser lane view: %+v", flat)
	}
	if _, ok := layoutWorkflow(jobs, 24, 20); ok {
		t.Fatal("narrow terminal should use the compact dependency list")
	}
	jobs[0].Needs = []string{"publish"}
	if _, ok := layoutWorkflow(jobs, 90, 20); ok {
		t.Fatal("cyclic graph should use the compact dependency list")
	}
}

func TestWorkflowGraphDrawsStagesAndStatusCards(t *testing.T) {
	jobs := []review.Job{
		{ID: "build", Name: "build", State: review.Passing},
		{ID: "test", Name: "integration tests", State: review.Failing, Needs: []string{"build"}},
	}
	layout, ok := layoutWorkflow(jobs, 74, 20)
	if !ok || !layout.framed {
		t.Fatal("expected framed graph")
	}
	c := screen.New(74, 12, nil)
	drawGraph(c, 0, 0, 12, 0, jobs, layout, "Stage", "")
	var out bytes.Buffer
	if err := screen.NewRenderer(&out).Draw(c); err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"Stage 1", "Stage 2", "╭", "╯", "›", "×", "integration tests"} {
		if !strings.Contains(out.String(), marker) {
			t.Errorf("missing graph element %q", marker)
		}
	}
}

func TestUnrelatedWorkflowWiresCanCrossButDoNotMerge(t *testing.T) {
	layout := graphLayout{lines: wireCells{}, crossings: map[point]bool{}}
	visited := map[point][]wirePart{}
	intersection := point{2, 2}
	if !layout.addWire(wireCells{intersection: left | right}, "one", "three", visited) ||
		!layout.addWire(wireCells{intersection: up | down}, "two", "four", visited) ||
		!layout.crossings[intersection] {
		t.Fatal("a straight crossing should be displayed distinctly")
	}
	if layout.addWire(wireCells{intersection: left | down}, "five", "six", visited) {
		t.Fatal("an unrelated branch must not be drawn over a crossing")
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
