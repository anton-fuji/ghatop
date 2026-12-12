package reviewui

import (
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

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
