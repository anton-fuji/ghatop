package actionsview

import (
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestSearchAndRefresh(t *testing.T) {
	var m Model
	a := review.RepositoryRun{ID: 1, Name: "CI", Branch: "main", Conclusion: "failure"}
	b := review.RepositoryRun{ID: 2, Name: "CI", Branch: "dev", Status: "in_progress"}
	m.Apply(Result{Runs: []review.RepositoryRun{a, b}})
	m.Move(1)
	m.BeginSearch()
	m.SetQuery("workflow:ci branch:Main status:失敗")
	if row, ok := m.Selected(); !ok || row.ID != 1 || m.Running() {
		t.Fatal("unexpected match")
	}
	m.Apply(Result{Runs: []review.RepositoryRun{b, a}})
	m.EndSearch(true)
	if row, ok := m.Selected(); !ok || row.ID != 2 || m.Index != 0 || !m.Running() {
		t.Fatal("lost original run")
	}
	m.Apply(Result{Runs: []review.RepositoryRun{a}})
	m.Apply(Result{Runs: []review.RepositoryRun{a}})
	m.OpenJobs()
	if _, ok := m.Selected(); ok || m.Parent() != nil {
		t.Fatal("silently selected a replacement")
	}
	m.Move(1)
	if row, ok := m.Selected(); !ok || row.ID != 1 {
		t.Fatal("failed to reselect")
	}
}

func TestParentRefresh(t *testing.T) {
	var m Model
	run := review.RepositoryRun{ID: 1, Attempt: 1, Status: "in_progress"}
	m.Apply(Result{Runs: []review.RepositoryRun{run}})
	m.OpenJobs()
	m.Apply(Result{Jobs: []review.RepositoryJob{{ID: 11, Name: "lint"}}})
	stale := review.RepositoryRun{ID: 2}
	m.Apply(Result{parent: &stale})
	if row, ok := m.Selected(); !ok || row.ID != 11 || m.Err != review.ErrActionChanged || m.Parent().ID != 1 {
		t.Fatal("stale response replaced jobs")
	}
	run.Attempt, run.Status = 2, "completed"
	m.Apply(Result{parent: &run, Jobs: []review.RepositoryJob{{ID: 12, Name: "lint"}}})
	if !m.Missing || m.Err != nil || m.Parent().Attempt != 2 {
		t.Fatal("attempt update lost")
	}
	if !m.Back() {
		t.Fatal("lost parent")
	}
	m.SetQuery("workflow:missing")
	m.SetQuery("")
	if row, ok := m.Selected(); !ok || row.Attempt != 2 || m.Running() {
		t.Fatal("filter reverted parent")
	}
}
