package reviewui

import (
	"context"

	"github.com/anton-fuji/ghatop/review"
)

type pageTab int

const (
	overviewTab pageTab = iota
	conversationTab
	filesTab
	checksTab
	jobLogTab // cache key only
	replayTab
)

type checkPane uint8

const (
	summaryPane checkPane = iota
	graphPane
	boothPane
	replayPane
)

type pageKey struct {
	tab pageTab
	pr  int
	run int64
	job string
}

type pageData struct {
	workflow     review.Workflow
	replay       review.Replay
	conversation review.Conversation
	files        []review.ChangedFile
	log          review.JobLog
	err          error
}

type pageResult struct {
	key    pageKey
	serial uint64
	data   pageData
}

func (a *app) selectedPR() (review.PR, bool) {
	for _, pr := range a.prs {
		if pr.Number == a.selected {
			return pr, true
		}
	}
	return review.PR{}, false
}

func (a *app) openTab(tab pageTab) {
	a.replay = replayState{}
	a.tab, a.detailFocus = tab, true
	if tab == checksTab {
		a.checkView = summaryPane
		a.runReplaced = false
	}
}

func (a *app) showChecks(view checkPane) {
	a.replay = replayState{}
	a.tab, a.detailFocus, a.checkView = checksTab, true, view
}

func (a *app) resetPagePositions() {
	a.replay = replayState{}
	a.workflowIndex, a.graphTop, a.checksTop, a.boothTop = 0, 0, 0, 0
	a.runReplaced = false
	a.checkChoice, a.revealCheck = "", false
	a.fileIndex, a.fileTop, a.talkTop = 0, 0, 0
}

func (a *app) pageRequest() (pageKey, func(context.Context) pageData) {
	if a.jobLog != nil {
		target, view := a.jobLog.target(), a.View
		return a.jobLog.key(), func(ctx context.Context) pageData {
			log, err := review.ReadJobLog(ctx, view, target.Check)
			return pageData{log: log, err: err}
		}
	}
	pr, ok := a.selectedPR()
	if !ok || (!a.detailFocus && a.width < splitAt) {
		return pageKey{}, nil
	}
	view := a.View
	key := pageKey{tab: a.tab, pr: pr.Number}
	switch a.tab {
	case checksTab:
		workflow, _, count := a.currentWorkflow()
		if a.checkView == replayPane {
			if count == 0 || a.runReplaced {
				return pageKey{}, nil
			}
			return a.replayKey(workflow), func(ctx context.Context) pageData {
				data, err := review.LoadReplay(ctx, view, workflow)
				return pageData{replay: data, err: err}
			}
		}
		if view.Source != "github" || workflow.RunID == 0 || workflow.HasGraph {
			break
		}
		key.run = workflow.RunID
		return key, func(ctx context.Context) pageData {
			loaded, err := review.LoadWorkflow(ctx, view.Repo, workflow)
			return pageData{workflow: loaded, err: err}
		}
	case conversationTab:
		return key, func(ctx context.Context) pageData {
			loaded, err := review.ReadConversation(ctx, view, pr)
			return pageData{conversation: loaded, err: err}
		}
	case filesTab:
		return key, func(ctx context.Context) pageData {
			loaded, err := review.ReadFiles(ctx, view, pr)
			return pageData{files: loaded, err: err}
		}
	}
	return pageKey{}, nil
}

func (a *app) cycleFile(key rune) {
	data := a.pages[pageKey{tab: filesTab, pr: a.selected}]
	count := len(data.files)
	if count < 2 {
		return
	}
	step := 1
	if key == '[' {
		step = count - 1
	}
	a.fileIndex = (a.fileIndex + step) % count
	a.fileTop = 0
}
