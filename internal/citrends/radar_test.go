package citrends

import (
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestRadarSignals(t *testing.T) {
	check := func(name, outcome string) review.Check { return review.Check{Name: name, Outcome: outcome} }
	runs := []review.HistoryRun{
		{HeadSHA: "a", Jobs: []review.Check{check("retry", "success"), check("sha", "failure"), check("changed", "success"), check("few", "success")}},
		{HeadSHA: "b", Jobs: []review.Check{check("retry", "failure"), check("sha", "skipped"), check("changed", "timed_out")}},
		{HeadSHA: "a", Jobs: []review.Check{check("retry", "success"), check("sha", "success"), check("changed", "success"), check("few", "cancelled")}, PreviousJobs: []review.Check{check("retry", "failure"), check("sha", "skipped"), check("changed", "failure"), check("changed", "failure")}},
	}
	rows := Radar(runs)
	if len(rows) != 4 || rows[0].Name != "retry" || rows[0].Before != Failed || rows[0].After != Passed || rows[0].Changes != 2 || rows[0].Passed != 2 || rows[0].Failed != 1 || rows[0].SameSHA {
		t.Fatalf("rerun leaked into trend: %+v", rows)
	}
	if rows[1].Name != "sha" || !rows[1].SameSHA || rows[1].Before != Absent || rows[1].Changes != 1 {
		t.Fatalf("same SHA: %+v", rows[1])
	}
	if rows[2].Name != "changed" || rows[2].Signal() != Variable {
		t.Fatalf("ambiguous retry: %+v", rows[2])
	}
	for i := range runs {
		runs[i].HeadSHA = ""
	}
	for _, row := range Radar(runs) {
		if row.SameSHA {
			t.Fatal("missing SHA treated as equal")
		}
	}
}
