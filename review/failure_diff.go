package review

import (
	"context"
	"errors"
	"fmt"
)

// LoadFailureDiff compares a loaded failure with the nearest earlier success
// in this workflow's history. FailedStep carries the two run IDs for display.
func LoadFailureDiff(ctx context.Context, view View, pr PR, workflow Workflow, check Check, current JobLog) (JobLog, error) {
	return compareFailure(ctx, view, workflow.RunID, check, current, func() (History, error) { return LoadHistory(ctx, view, pr, workflow) })
}

// FailureDiff compares the selected job using an already verified snapshot.
func (h History) FailureDiff(ctx context.Context, view View, check Check, current JobLog) (JobLog, error) {
	return compareFailure(ctx, view, h.runID, check, current, func() (History, error) {
		if h.demo && view.Source == "demo" || h.repo != "" && view.Source == "github" && h.repo == view.Repo {
			return h, nil
		}
		return History{}, errors.New("history belongs to a different source")
	})
}

func compareFailure(ctx context.Context, view View, runID int64, check Check, current JobLog, load func() (History, error)) (JobLog, error) {
	local := func(ja, en string) string {
		if view.Locale == "ja" {
			return ja
		}
		return en
	}
	if err := ctx.Err(); err != nil {
		return JobLog{}, err
	}
	demo := view.Source == "demo"
	if check.State != Failing || check.Name == "" || check.RunID != runID || (!demo && check.JobID <= 0) {
		return JobLog{}, errors.New(local("失敗したジョブを選択してください", "Select a failed Actions job"))
	}
	if len(current.Lines) == 0 || len(current.Lines) > maxJobLogLines {
		return JobLog{}, errors.New(local("失敗ログを比較できません", "The failure log is empty or too large"))
	}
	history, err := load()
	if err != nil {
		return JobLog{}, fmt.Errorf("%s: %w", local("履歴の取得に失敗", "Cannot load history"), err)
	}
	if demo && len(history.Runs) > 0 {
		check.RunID = history.Runs[len(history.Runs)-1].ID
	}
	base, verified := previousSuccess(history, check)
	if !verified {
		return JobLog{}, errors.New(local("直近の履歴で対象の実行とジョブを一意に確認できません", "Cannot uniquely identify this run and job in recent history"))
	}
	if base.RunID == 0 {
		return JobLog{}, errors.New(local("直近の履歴に同名ジョブの成功記録がありません", "No earlier success for this job in recent history"))
	}
	previous, err := ReadJobLog(ctx, view, base)
	if err != nil {
		return JobLog{}, fmt.Errorf("%s %d: %w", local("成功ログの取得に失敗 · 実行", "Cannot read successful log · run"), base.RunID, err)
	}
	if len(previous.Lines) == 0 {
		return JobLog{}, errors.New(local("成功時のログに出力がありません", "The successful job log is empty"))
	}
	lines, err := diffJobLines(ctx, previous.Lines, current.Lines)
	if err != nil {
		return JobLog{}, err
	}
	if len(lines) == 0 {
		lines = []string{local("比較した範囲に差分はありません", "No changes in the compared logs")}
	}
	return JobLog{
		Lines: lines, FailedLine: 0, FailedStep: fmt.Sprintf("✓ %d → × %d", base.RunID, check.RunID),
		BaselineRunID: base.RunID, BaselineJobID: base.JobID,
		Truncated: previous.Truncated || current.Truncated,
	}, nil
}

// Match the entire concrete name, including all matrix dimensions. Require
// an exact job ID in the selected attempt before considering earlier runs.
// The bool reports whether the selected failure itself could be verified.
func previousSuccess(history History, selected Check) (Check, bool) {
	verified := false
	for i := len(history.Runs) - 1; i >= 0; i-- {
		run := history.Runs[i]
		if !verified && run.ID != selected.RunID {
			continue
		}
		var match Check
		n := 0
		for _, job := range run.Jobs {
			if job.Name == selected.Name {
				match = job
				n++
			}
		}
		if !verified {
			if n != 1 || match.RunID != selected.RunID || match.JobID != selected.JobID || match.State != Failing {
				return Check{}, false
			}
			verified = true
			continue
		}
		// Passing includes skipped and neutral checks. Only success qualifies.
		if n == 1 && match.RunID == run.ID && match.Outcome == "success" {
			return match, true
		}
	}
	return Check{}, verified
}

// Both logs are capped at maxJobLogLines (2500) by the job reader. Intern
// lines once so long repeated prefixes do not multiply the comparison cost.
// jobLogLine also strips a timestamp printed by a nested logging tool.
func diffJobLines(ctx context.Context, old, now []string) ([]string, error) {
	ids := make(map[string]int, len(old)+len(now))
	keys := func(lines []string) []int {
		keys := make([]int, len(lines))
		for i, line := range lines {
			_, text := jobLogLine(line)
			if _, ok := ids[text]; !ok {
				ids[text] = len(ids)
			}
			keys[i] = ids[text]
		}
		return keys
	}
	a, b := keys(old), keys(now)
	// Longest common subsequence. Store only the next row of lengths
	// and one byte per cell for reconstruction (at most 6.25 MB).
	path := make([]byte, len(a)*len(b))
	length := make([]int, len(b)+1)
	for i := len(a) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		diagonal := 0
		for j := len(b) - 1; j >= 0; j-- {
			below := length[j]
			cell := i*len(b) + j
			switch {
			case a[i] == b[j]:
				length[j] = diagonal + 1
				path[cell] = ' '
			case below >= length[j+1]:
				path[cell] = '-'
			default:
				length[j] = length[j+1]
				path[cell] = '+'
			}
			diagonal = below
		}
	}

	edits := make([]string, 0, len(a)+len(b))
	for i, j := 0, 0; i < len(a) || j < len(b); {
		var op byte
		switch {
		case i == len(a):
			op = '+'
		case j == len(b):
			op = '-'
		default:
			op = path[i*len(b)+j]
		}
		if op == '-' {
			edits = append(edits, "- "+old[i])
		} else {
			edits = append(edits, string(op)+" "+now[j])
			j++
		}
		if op != '+' {
			i++
		}
	}
	return logHunks(edits), nil
}

func logHunks(edits []string) []string {
	const contextLines = 2
	var lines []string
	old, now, cursor := 0, 0, 0
	for i := 0; i < len(edits); i++ {
		if edits[i][0] == ' ' {
			continue
		}
		start := max(0, i-contextLines)
		end := min(len(edits), i+contextLines+1)
		for j := i + 1; j < min(len(edits), end+contextLines+1); j++ {
			if edits[j][0] != ' ' {
				end = min(len(edits), j+contextLines+1)
			}
		}
		old += start - cursor
		now += start - cursor
		before, after := old, now
		for _, line := range edits[start:end] {
			if line[0] != '+' {
				old++
			}
			if line[0] != '-' {
				now++
			}
		}
		lines = append(lines, fmt.Sprintf("@@ -%d,%d +%d,%d @@", min(old, before+1), old-before, min(now, after+1), now-after))
		lines = append(lines, edits[start:end]...)
		cursor, i = end, end-1
	}
	return lines
}
