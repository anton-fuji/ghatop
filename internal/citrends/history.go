// Package citrends compares job results across workflow runs, oldest first.
package citrends

import (
	"cmp"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
)

type Result uint8

const (
	Absent Result = iota
	Passed
	Failed
	Excluded
	Duplicate
)

func (r Result) counted() bool { return r == Passed || r == Failed }

func (r Result) add(outcome string) Result {
	if r != Absent {
		return Duplicate
	}
	switch strings.ToLower(outcome) {
	case "success":
		return Passed
	case "failure", "timed_out":
		return Failed
	}
	return Excluded
}

type Trend struct {
	Name                    string
	Results                 []Result
	Passed, Failed, Changes int
}

// History counts only unambiguous passes and failures. Missing or excluded
// samples do not break the sequence when counting changes.
func History(runs []review.HistoryRun) []Trend {
	byName := map[string]*Trend{}
	for i, run := range runs {
		for _, job := range run.Jobs {
			row := byName[job.Name]
			if row == nil {
				row = &Trend{Name: job.Name, Results: make([]Result, len(runs))}
				byName[job.Name] = row
			}
			row.Results[i] = row.Results[i].add(job.Outcome)
		}
	}
	rows := make([]Trend, 0, len(byName))
	for _, row := range byName {
		var previous Result
		for _, result := range row.Results {
			switch result {
			case Passed:
				row.Passed++
			case Failed:
				row.Failed++
			default:
				continue
			}
			if previous != Absent && previous != result {
				row.Changes++
			}
			previous = result
		}
		rows = append(rows, *row)
	}
	slices.SortFunc(rows, func(a, b Trend) int {
		if x := cmp.Compare(b.Failed, a.Failed); x != 0 {
			return x
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return rows
}

// JobHistory finds the last success strictly before the selected run.
// Without an exact run match there is no reliable baseline.
func JobHistory(runs []review.HistoryRun, name string, runID int64) ([]Result, int64) {
	var results []Result
	var prior int64
	for i, run := range runs {
		for _, job := range run.Jobs {
			if job.Name != name {
				continue
			}
			if results == nil {
				results = make([]Result, len(runs))
			}
			results[i] = results[i].add(job.Outcome)
		}
	}
	for i, result := range results {
		if runs[i].ID == runID {
			return results, prior
		}
		if result == Passed {
			prior = runs[i].ID
		}
	}
	return results, 0
}

// Count returns passing and total samples in a time window.
func Count(results []Result) (passed, total int) {
	for _, r := range results {
		if r == Passed {
			passed++
		}
		if r.counted() {
			total++
		}
	}
	return passed, total
}

// DurationChange compares consecutive runs only when both timings are known.
func DurationChange(runs []review.HistoryRun) (float64, bool) {
	n := len(runs)
	if n < 2 || runs[n-1].Duration <= 0 || runs[n-2].Duration <= 0 {
		return 0, false
	}
	return 100 * (float64(runs[n-1].Duration)/float64(runs[n-2].Duration) - 1), true
}
