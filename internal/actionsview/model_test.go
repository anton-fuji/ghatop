package actionsview

import (
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestSearchAndRefresh(t *testing.T) {
	var m Model
	a := review.RepositoryRun{ID: 1, Name: "CI", Branch: "main", Conclusion: "failure"}
	b := review.RepositoryRun{ID: 2, Name: "CI", Branch: "dev", Status: "in_progress"}
	m.Apply(Result{Runs: []review.RepositoryRun{a, b}})
	m.Move(1)
	m.BeginSearch()
	m.SetQuery("workflow:ci branch:main status:失敗")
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

func TestRunFiltersMatchTheIntendedRun(t *testing.T) {
	var m Model
	m.Apply(Result{Runs: []review.RepositoryRun{
		{ID: 100, Number: 1821, Name: "CI", Title: "Add examples", Branch: "main-old", Conclusion: "failure"},
		{ID: 101, Number: 182, Name: "CI", Title: "Fix: handle empty response", HeadSHA: "a34f812bc", Branch: "main", Conclusion: "failure"},
		{ID: 102, Number: 183, Name: "CI", Title: "日本語を追加", Branch: "domain", Conclusion: "failure"},
		{ID: 103, Number: 184, Name: "CI", Title: "Fix drift", Branch: "feature/sync", Conclusion: "success"},
		{ID: 104, Number: 185, Name: "CI", Branch: "feature/api/docs", Conclusion: "failure"},
		{ID: 105, Branch: "Main", Conclusion: "failure"},
	}})
	for _, tc := range []struct {
		query string
		count int
		first int64
	}{
		{"branch:main status:failure", 1, 101},
		{"BRANCH:Main", 1, 105}, {"branch:MAIN", 0, 0}, {"main", 4, 100},
		{"branch:feature/*", 1, 103},
		{"branch:feature/*/*", 1, 104},
		{"branch:feature/[", 0, 0},
		{"workflow:ci title:empty sha:A34F812", 1, 101},
		{"FIX", 2, 101},
		{"日本語", 1, 102},
		{"run:182", 1, 101},
		{"#182", 1, 101},
		{"182", 2, 100},
		{"a34f812", 1, 101},
		{"sha:812bc", 0, 0},
	} {
		m.SetQuery(tc.query)
		if len(m.Rows) != tc.count || tc.count > 0 && m.Rows[0].ID != tc.first {
			t.Errorf("%q: matched %+v", tc.query, m.Rows)
		}
	}
}

func TestRowClockAfterRefresh(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var m Model
	run := review.RepositoryRun{ID: 10, Status: "in_progress", Started: start}
	m.Apply(Result{Runs: []review.RepositoryRun{run}})
	m.OpenJobs()
	job := review.RepositoryJob{ID: 20, RunID: run.ID, Status: "in_progress", Started: start}
	for _, status := range []string{"in_progress", "completed", "skipped", "queued"} {
		run.Status, job.Status = status, status
		if status == "completed" || status == "skipped" {
			run.Status, job.Status = "completed", "completed"
			run.Updated, job.Completed = start.Add(9*time.Second), start.Add(7*time.Second)
			run.Conclusion, job.Conclusion = "success", "success"
			if status == "skipped" {
				run.Conclusion, job.Conclusion = "skipped", "skipped"
			}
		} else {
			run.Conclusion, job.Conclusion = "", ""
		}
		m.Apply(Result{parent: &run, Jobs: []review.RepositoryJob{job}})
		for _, now := range []time.Time{start.Add(-time.Second), start.Add(20 * time.Second), start.Add(2 * time.Minute)} {
			if m.Parent().Duration(now) != run.Duration(now) || m.Rows[0].Duration(now) != job.Duration(now) {
				t.Fatalf("%s at %v: run %v job %v", status, now, m.Parent().Duration(now), m.Rows[0].Duration(now))
			}
		}
	}
}

func TestCancelSearchAfterRefresh(t *testing.T) {
	original := review.RepositoryRun{ID: 105, Name: "CI"}
	preview := review.RepositoryRun{ID: 101, Name: "push"}
	other := review.RepositoryRun{ID: 103, Name: "test"}
	for _, keep := range []bool{true, false} {
		var m Model
		m.Apply(Result{Runs: []review.RepositoryRun{original, preview}})
		m.BeginSearch()
		m.SetQuery("workflow:push")
		runs := []review.RepositoryRun{other}
		if keep {
			runs = append(runs, original)
		}
		m.Apply(Result{Runs: runs})
		if !m.Missing {
			t.Fatal("preview was removed")
		}
		m.EndSearch(true)
		if row, ok := m.Selected(); ok != keep || ok && row.ID != original.ID {
			t.Fatalf("keep=%t, selected=%t, ID=%d", keep, ok, row.ID)
		}
		if !keep {
			m.BeginSearch()
			m.EndSearch(true)
			if _, ok := m.Selected(); ok {
				t.Fatal("restored an unrelated run without an original ID")
			}
		}
	}
}
