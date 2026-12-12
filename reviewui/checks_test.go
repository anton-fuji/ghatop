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
