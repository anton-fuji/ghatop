package reviewui

import (
	"context"
	"slices"
	"time"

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
	historyTab
	failureDiffTab
)

type checkPane uint8

const (
	summaryPane checkPane = iota
	graphPane
	replayPane
	historyPane
)

type pageKey struct {
	radar bool
	tab   pageTab
	pr    int
	run   int64
	job   string
}

type pageData struct {
	historyBase  pageKey
	historyAt    time.Time
	workflow     review.Workflow
	replay       review.Replay
	history      review.History
	conversation review.Conversation
	files        []review.ChangedFile
	log          review.JobLog
	err          error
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
	if !a.focusDetail() {
		return
	}
	a.replay = replayState{}
	a.local = detailSearch{}
	a.tab = tab
	if tab == checksTab {
		a.chooseInitialWorkflow()
		a.checkView = summaryPane
		a.runReplaced = false
	}
}

func (a *app) showChecks(view checkPane) {
	if !a.focusDetail() {
		return
	}
	a.replay = replayState{}
	a.chooseInitialWorkflow()
	a.local = detailSearch{}
	a.tab, a.checkView = checksTab, view
}

func (a *app) resetPagePositions() {
	a.local = detailSearch{}
	a.replay = replayState{}
	a.workflowIndex, a.graphTop, a.checksTop = 0, 0, 0
	a.runReplaced = false
	a.workflowChosen = false
	a.historyTop = 0
	a.radar = false
	a.checkChoice, a.revealCheck = "", false
	a.fileIndex, a.fileTop, a.talkTop = 0, 0, 0
	a.pendingFile, a.fileReplaced = "", false
}

func (a *app) pageRequest() (pageKey, func(context.Context) pageData) {
	if a.runs.open {
		return pageKey{}, nil
	}
	if a.jobLog != nil {
		target, view := a.jobLog.target(), a.View
		if v := a.jobLog; v.original != nil {
			return v.key(), a.historyRequest(v.original.pr, v.original.workflow, false, v)
		}
		return a.jobLog.key(), func(ctx context.Context) pageData {
			log, err := review.ReadJobLog(ctx, view, target.Check)
			return pageData{log: log, err: err}
		}
	}
	pr, ok := a.selectedPR()
	if !ok || (!a.detailFocus && (a.width < splitAt || a.zoomList())) {
		return pageKey{}, nil
	}
	view := a.View
	key := pageKey{tab: a.tab, pr: pr.Number}
	switch a.tab {
	case checksTab:
		workflow, _, count := a.currentWorkflow()
		if a.checkView == historyPane {
			if !a.detailFocus || count == 0 || a.runReplaced || (view.Source != "demo" && workflow.RunID == 0) {
				return pageKey{}, nil
			}
			return a.historyKey(workflow), a.historyRequest(pr, workflow, a.radar, nil)
		}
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

func (a *app) restoreFile(files []review.ChangedFile) {
	name := a.pendingFile
	a.pendingFile, a.fileReplaced = "", false
	if name == "" {
		return
	}
	i := slices.IndexFunc(files, func(f review.ChangedFile) bool { return f.Filename == name })
	if i < 0 {
		i = slices.IndexFunc(files, func(f review.ChangedFile) bool {
			return f.Status == "renamed" && f.PreviousFilename == name
		})
	}
	if i >= 0 {
		if a.zoom.top == &a.fileTop && a.zoom.file == a.fileIndex {
			a.zoom.file = i
		}
		a.fileIndex = i
		return
	}
	a.fileIndex, a.fileTop, a.fileReplaced = 0, 0, true
	if a.tab == filesTab {
		a.local = detailSearch{}
	}
	if a.zoom.top == &a.fileTop {
		a.zoom.top = nil
	}
}

func (a *app) cycleFile(key rune) {
	a.fileReplaced = false
	data := a.pages[pageKey{tab: filesTab, pr: a.selected}]
	count := len(data.files)
	if count < 2 {
		return
	}
	step := 1
	if key == '[' {
		step = count - 1
	}
	a.local = detailSearch{}
	a.fileIndex = (a.fileIndex + step) % count
	a.fileTop = 0
}
