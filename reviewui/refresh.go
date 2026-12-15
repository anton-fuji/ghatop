package reviewui

import (
	"fmt"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// applyRefresh retains identities before replacing a snapshot. It returns true
// when the pending page request should be canceled.
func (a *app) applyRefresh(result fetchResult, pending pageKey) bool {
	run, _, runCount := a.currentWorkflow()
	selected := a.selected
	reading := a.detailFocus || a.titleOpen || a.jobLog != nil
	if a.detailFocus && a.tab == checksTab && a.checkChoice == "" {
		workflow, _, _, _, _ := a.displayWorkflow()
		jobs := a.checkJobs(workflow)
		if len(jobs) > 0 {
			a.checkChoice = jobs[0].failures[0].Key()
		}
	}
	var cancel bool
	if result.automatic {
		cancel = a.invalidateChangedPages(result.prs, pending)
	} else {
		// A PR refresh can finish after a log was opened. Preserve its
		// contents and row offsets until the reader explicitly reloads it.
		for key := range a.pages {
			if v := a.jobLog; v == nil || key != v.key() && (v.original == nil || key != v.original.key()) {
				a.invalidatePage(key)
			}
		}
		cancel = true
	}
	a.lastRefresh = time.Now()
	a.activity.observe(a.prs, result.prs)
	a.trackChanges(result.prs, a.lastRefresh)
	a.prs = result.prs
	a.status = message{}
	if _, found := a.selectedPR(); !reading || !found {
		a.reconcileAfterRefresh()
		if reading && selected != 0 && !found {
			a.detailFocus = false
			a.titleOpen = false
			a.status = message{"元のPRが一覧にありません", "Previous PR is no longer available"}
		}
	}
	if runCount > 0 && selected == a.selected && (a.workflowChosen || a.tab == checksTab) {
		a.retainWorkflow(run)
	}
	return cancel
}

// A file's index only identifies it within a single GitHub response.
// Keep the path through intervening polls, retries and tab changes.
func (a *app) invalidatePage(key pageKey) {
	if key.tab == filesTab && key.pr == a.selected {
		a.fileReplaced = false
		if files := a.pages[key].files; a.fileIndex < len(files) {
			a.pendingFile = files[a.fileIndex].Filename
		}
	}
	delete(a.pages, key)
}

func (a *app) invalidateChangedPages(next []review.PR, pending pageKey) bool {
	before, after := make(map[int]review.PR, len(a.prs)), make(map[int]review.PR, len(next))
	for _, pr := range a.prs {
		before[pr.Number] = pr
	}
	for _, pr := range next {
		after[pr.Number] = pr
	}
	changed := func(key pageKey) bool {
		if key.pr == 0 || key.tab == jobLogTab || key.tab == failureDiffTab {
			return false
		}
		old, oldOK := before[key.pr]
		fresh, newOK := after[key.pr]
		if !oldOK || !newOK || old.HeadOID != fresh.HeadOID {
			return true
		}
		if key.tab == replayTab {
			page, loaded := a.pages[key]
			if !sameRunChecks(key.run, old.Checks, fresh.Checks) {
				return true
			}
			if !loaded {
				return false
			}
			for _, job := range page.replay.Jobs {
				if !job.Finished {
					return true
				}
			}
			return page.err != nil || len(page.replay.Jobs) == 0
		}
		if key.tab == checksTab || key.tab == historyTab {
			return !sameRunChecks(key.run, old.Checks, fresh.Checks)
		}
		return !old.UpdatedAt.Equal(fresh.UpdatedAt)
	}
	for key := range a.pages {
		if changed(key) {
			a.invalidatePage(key)
		}
	}
	return changed(pending)
}

func sameRunChecks(runID int64, before, after []review.Check) bool {
	counts := make(map[review.Check]int)
	for _, check := range before {
		if check.RunID == runID {
			counts[check]++
		}
	}
	for _, check := range after {
		if check.RunID != runID {
			continue
		}
		if counts[check] == 0 {
			return false
		}
		counts[check]--
		if counts[check] == 0 {
			delete(counts, check)
		}
	}
	return len(counts) == 0
}

func (a *app) refreshStatus(width int) string {
	if a.loading {
		if a.lastRefresh.IsZero() {
			return a.label(loadingPRs)
		}
		return a.tr("CIを更新中", "Refreshing CI")
	}
	if a.jobLog == nil && a.detailFocus && a.tab == checksTab && a.checkChoiceLost() && a.hasCheckJobs() {
		return a.label(selectAnotherJob)
	}
	if a.jobLog == nil && a.detailFocus {
		if pr, ok := a.selectedPR(); ok && !a.matchesPR(pr) {
			back := a.bind.prs.label("h")
			for _, label := range []string{
				a.tr(" 一覧 · 選択中のPRは絞り込み対象外", " List · PR is outside the filter"),
				a.tr(" 一覧 · 絞り込み対象外", " List · Filtered out"),
				a.tr(" 一覧 · 対象外", " List · Filtered"),
			} {
				if screen.TextWidth(back+label) <= width-4 {
					return back + label
				}
			}
			return back + a.tr(" · 対象外", " · Filtered")
		}
	}
	if a.jobLog == nil && a.canOpenJobLog() {
		workflow, _, _, _, _ := a.displayWorkflow()
		if len(workflow.Jobs) > 0 && !a.hasCheckJobs() {
			for _, job := range workflow.Jobs {
				if job.State == review.Failing {
					return a.tr("この実行の失敗ログは開けません", "Failed job logs unavailable")
				}
			}
			return a.tr("この実行に失敗ジョブなし", "No failed jobs in this run")
		}
	}
	if interval := a.pollInterval(); interval > 0 && !a.lastRefresh.IsZero() {
		at := a.lastRefresh.Format("15:04:05")
		if width < 46 {
			return fmt.Sprintf("↻ %s · %s", interval, at)
		}
		return fmt.Sprintf(a.tr("↻ %s ごとに更新 · 最終 %s", "↻ Auto %s · updated %s"), interval, at)
	}
	return ""
}
