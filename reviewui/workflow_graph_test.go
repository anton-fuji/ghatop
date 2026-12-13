package reviewui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/workflowgraph"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestWorkflowGraphDrawsStagesAndStatusCards(t *testing.T) {
	jobs := []review.Job{
		{ID: "build", Name: "build", State: review.Passing},
		{ID: "test", Name: "integration tests", State: review.Failing, Needs: []string{"build"}},
	}
	layout, ok := workflowgraph.Build(jobs, 74, 20)
	if !ok || !layout.Framed {
		t.Fatal("expected framed graph")
	}
	c := screen.New(74, 12, nil)
	(&app{}).drawGraph(c, 0, 0, 12, 0, jobs, layout, "Stage", "")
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
