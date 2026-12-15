package reviewui

import (
	"fmt"

	"github.com/anton-fuji/ghatop/review"
)

type message struct{ ja, en string }

func (m message) text(locale string) string {
	if locale == "ja" {
		return m.ja
	}
	return m.en
}

// Keep both translations until draw time so a locale switch also updates
// notices that were created before the switch.
func (a *app) label(m message) string { return m.text(a.View.Locale) }

func (a *app) tr(ja, en string) string { return a.label(message{ja, en}) }

// Shared labels belong here. Keep screen-specific prose next to its use.
var (
	loadingPRs       = message{"PRを読み込み中", "Loading pull requests"}
	hiddenByFilter   = hint(shortcut('f'), "絞込 · %d件非表示", "Filter · %d hidden")
	checksLabel      = message{"チェック", "Checks"}
	noChecks         = message{"チェックなし", "No checks"}
	openLogHint      = hint(shortcut('\r'), "ログ", "Log")
	selectAnotherJob = message{"{ } でジョブを選び直す", "{ } Select another failed job"}
	failedLabel      = message{"失敗", "failed"}
	passedLabel      = message{"成功", "passed"}
	skippedLabel     = message{"スキップ", "skipped"}
	unknownLabel     = message{"不明", "unknown"}
)

func (a *app) tabLabels(width int) [4]string {
	switch {
	case width < 23:
		return [4]string{}
	case width < 34:
		return [4]string{"PR", a.tr("話", "Talk"), a.tr("差", "Diff"), "CI"}
	case width < 59:
		return [4]string{a.tr("概要", "PR"), a.tr("会話", "Talk"), a.tr("差分", "Diff"), "CI"}
	default:
		return [4]string{a.tr("概要", "Overview"), a.tr("会話", "Conversation"), a.tr("変更ファイル", "Files changed"), a.label(checksLabel)}
	}
}

func (a *app) checkPaneLabel() string {
	switch a.checkView {
	case historyPane:
		if a.radar {
			return a.tr("レーダー", "Radar")
		}
		return a.tr("履歴", "History")
	case replayPane:
		return a.tr("再生", "Replay")
	case boothPane:
		return a.tr("実況", "Booth")
	case graphPane:
		return a.tr("依存図", "Graph")
	default:
		return ""
	}
}

func stateLabel(a *app, filter review.Filter) string {
	switch filter {
	case review.Failing:
		return a.label(failedLabel)
	case review.Passing:
		return a.label(passedLabel)
	case review.Pending:
		return a.tr("未確定", "pending")
	default:
		return a.tr("すべて", "all")
	}
}

func (a *app) sourceLabel() string {
	if a.View.Source == "demo" {
		return a.tr("ghatop  [デモ]", "ghatop  [Demo]")
	}
	if a.View.Source == "github" {
		if a.runs.open || (a.jobLog != nil && a.jobLog.repository) {
			return "ghatop / " + a.View.Repo
		}
		scope := a.tr("全PR", "All PRs")
		if a.View.Scope == "requested" {
			scope = a.tr("レビュー依頼", "Review requests")
		}
		return "ghatop / " + a.View.Repo + "  [" + scope + "]"
	}
	return "ghatop / " + a.View.Source
}

func (a *app) compactCILabel(state review.Filter) string {
	switch state {
	case review.Failing:
		return a.tr("失敗", "fail")
	case review.Passing:
		return a.tr("成功", "pass")
	default:
		return a.tr("未確定", "wait")
	}
}

func (a *app) prReviewLabel(pr review.PR, compact bool) string {
	if pr.Draft {
		return a.tr("下書き", "Draft")
	}
	if pr.ReviewDecision == "" {
		return a.tr("オープン", "Open")
	}
	if compact {
		switch pr.ReviewDecision {
		case "REVIEW_REQUIRED":
			return a.tr("要レビュー", "Review due")
		case "CHANGES_REQUESTED":
			return a.tr("変更依頼", "Changes req.")
		}
	}
	return a.reviewState(pr.ReviewDecision)
}

func (a *app) reviewState(value string) string {
	switch value {
	case "APPROVED":
		return a.tr("承認済み", "Approved")
	case "CHANGES_REQUESTED":
		return a.tr("変更依頼あり", "Changes requested")
	case "REVIEW_REQUIRED":
		return a.tr("レビュー待ち", "Review required")
	default:
		return value
	}
}

func (a *app) mergeState(value string) string {
	switch value {
	case "CLEAN":
		return a.tr("マージ可能", "Ready to merge")
	case "BLOCKED":
		return a.tr("マージ条件未達", "Merge blocked")
	case "BEHIND":
		return a.tr("ベースより遅延", "Behind base")
	case "DIRTY":
		return a.tr("競合あり", "Conflicts")
	case "UNSTABLE":
		return a.tr("チェック未確定", "Checks unstable")
	case "HAS_HOOKS":
		return a.tr("マージ時にフック実行", "Merge hooks")
	case "UNKNOWN":
		return a.tr("マージ状態未確定", "Merge state unknown")
	default:
		return value
	}
}

func (a *app) changedFileLabels(count int) (full, short string) {
	if count == 1 {
		return a.tr("1 ファイル変更", "1 file changed"), a.tr("1件", "1 file")
	}
	return fmt.Sprintf(a.tr("%d ファイル変更", "%d files changed"), count), fmt.Sprintf(a.tr("%d件", "%d files"), count)
}
