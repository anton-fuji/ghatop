package workflowgraph

import (
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestWorkflowLayoutBranchesAndMerges(t *testing.T) {
	jobs := []review.Job{
		{ID: "prepare"},
		{ID: "build", Needs: []string{"prepare"}},
		{ID: "test", Needs: []string{"prepare"}},
		{ID: "publish", Needs: []string{"build", "test"}},
	}
	layout, ok := Build(jobs, 90, 20)
	if !ok {
		t.Fatal("wide terminal should use the graph")
	}
	if layout.Positions["prepare"].X >= layout.Positions["build"].X ||
		layout.Positions["build"].X != layout.Positions["test"].X ||
		layout.Positions["build"].Y == layout.Positions["test"].Y ||
		layout.Positions["test"].X >= layout.Positions["publish"].X ||
		len(layout.Arrows) != 3 || !layout.Framed || len(layout.Stages) != 3 {
		t.Fatalf("unexpected positions or Arrows: %+v", layout)
	}
	if flat, ok := Build(jobs, 90, 6); !ok || flat.Framed || flat.Height >= layout.Height {
		t.Fatalf("short viewport must retain a denser lane view: %+v", flat)
	}
	if _, ok := Build(jobs, 24, 20); ok {
		t.Fatal("narrow terminal should use the compact dependency list")
	}
	jobs[0].Needs = []string{"publish"}
	if _, ok := Build(jobs, 90, 20); ok {
		t.Fatal("cyclic graph should use the compact dependency list")
	}
}

func TestUnrelatedWorkflowWiresCanCrossButDoNotMerge(t *testing.T) {
	layout := Layout{Wires: wireCells{}, Crossings: map[Point]bool{}}
	visited := map[Point][]wirePart{}
	intersection := Point{2, 2}
	if !layout.addWire(wireCells{intersection: Left | Right}, "one", "three", visited) ||
		!layout.addWire(wireCells{intersection: up | down}, "two", "four", visited) ||
		!layout.Crossings[intersection] {
		t.Fatal("a straight crossing should be displayed distinctly")
	}
	if layout.addWire(wireCells{intersection: Left | down}, "five", "six", visited) {
		t.Fatal("an unrelated branch must not be drawn over a crossing")
	}
}
