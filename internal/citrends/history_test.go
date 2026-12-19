package citrends

import (
	"slices"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestHistoryPassRateAndFlips(t *testing.T) {
	var runs []review.HistoryRun
	for i, result := range []string{"success", "cancelled", "failure", "skipped", "timed_out", "success", "neutral", "success"} {
		run := review.HistoryRun{Jobs: []review.Check{{Name: "test", Outcome: result}}}
		if i == 6 {
			run.Jobs = nil
		}
		if i == 7 {
			run.Jobs = append(run.Jobs, run.Jobs[0])
		}
		runs = append(runs, run)
	}
	row := History(runs)[0]
	if row.Passed != 2 || row.Failed != 2 || row.Changes != 2 || !slices.Equal(row.Results, []Result{Passed, Excluded, Failed, Excluded, Failed, Passed, Absent, Duplicate}) {
		t.Fatalf("%+v", row)
	}
}

func TestJobHistoryBaseline(t *testing.T) {
	pass := review.Check{Name: "test", Outcome: "success"}
	runs := []review.HistoryRun{
		{ID: 1, Jobs: []review.Check{pass}},
		{ID: 2, Jobs: []review.Check{pass, pass}},
		{ID: 3},
		{ID: 4, Jobs: []review.Check{{Name: "test", Outcome: "failure"}}},
		{ID: 5, Jobs: []review.Check{pass}},
	}
	for id, want := range map[int64]int64{1: 0, 4: 1, 5: 1, 6: 0} {
		results, prior := JobHistory(runs, "test", id)
		if !slices.Equal(results, History(runs)[0].Results) || prior != want {
			t.Errorf("run %d: %v baseline %d, want %d", id, results, prior, want)
		}
	}
	if results, id := JobHistory(runs, "missing", 4); len(results) != 0 || id != 0 {
		t.Fatalf("unexpected match: %v %d", results, id)
	}
}

func TestDurationChange(t *testing.T) {
	runs := []review.HistoryRun{{Duration: time.Second}, {Duration: 1500 * time.Millisecond}, {}}
	if change, ok := DurationChange(runs[:2]); !ok || change != 50 {
		t.Fatal(change, ok)
	}
	for _, window := range [][]review.HistoryRun{nil, runs[:1], runs, {{}, runs[1]}} {
		if _, ok := DurationChange(window); ok {
			t.Fatal("compared unknown durations")
		}
	}
}
