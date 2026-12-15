package citrends

import (
	"cmp"
	"slices"

	"github.com/anton-fuji/ghatop/review"
)

type RadarRow struct {
	Trend
	Before, After Result
	SameSHA       bool
}

type Signal uint8

const (
	NoSignal Signal = iota
	Variable
	SameSHA
	Retry
)

// Signal prioritizes changes observed on the same code over changes between runs.
func (r RadarRow) Signal() Signal {
	switch {
	case r.Before != Absent:
		return Retry
	case r.SameSHA:
		return SameSHA
	case r.Changes >= 2:
		return Variable
	default:
		return NoSignal
	}
}

// Radar considers previous attempts as evidence of a flip, never as extra
// samples in the timeline or pass rate. Only the latest retry flip is retained.
func Radar(runs []review.HistoryRun) []RadarRow {
	previous := make([]map[string]Result, len(runs))
	for i, run := range runs {
		if len(run.PreviousJobs) == 0 {
			continue
		}
		results := make(map[string]Result)
		for _, job := range run.PreviousJobs {
			results[job.Name] = results[job.Name].add(job.Outcome)
		}
		previous[i] = results
	}
	rows := History(runs)
	out := make([]RadarRow, len(rows))
	for i, trend := range rows {
		row := RadarRow{Trend: trend}
		bySHA := make(map[string]Result)
		for j, result := range trend.Results {
			if !result.counted() {
				continue
			}
			if before := previous[j][trend.Name]; before.counted() && before != result {
				row.Before, row.After = before, result
			}
			if sha := runs[j].HeadSHA; sha != "" {
				if before := bySHA[sha]; before != Absent && before != result {
					row.SameSHA = true
				}
				bySHA[sha] = result
			}
		}
		out[i] = row
	}
	slices.SortStableFunc(out, func(a, b RadarRow) int {
		if x := cmp.Compare(b.Signal(), a.Signal()); x != 0 {
			return x
		}
		return cmp.Compare(b.Changes, a.Changes)
	})
	return out
}
