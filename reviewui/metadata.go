package reviewui

import (
	"fmt"
	"strings"

	"github.com/anton-fuji/ghatop/review"
)

type changeStats struct {
	shortLabel     string
	added, deleted int
}

func (a *app) metadata(pr review.PR) []detailLine {
	var metadata []detailLine
	if pr.HasDiffStats {
		label := fmt.Sprintf(a.tr("%d ファイル変更", "%d files changed"), pr.ChangedFiles)
		if pr.ChangedFiles == 1 {
			label = a.tr("1 ファイル変更", "1 file changed")
		}
		short := fmt.Sprintf(a.tr("%d件", "%d files"), pr.ChangedFiles)
		if pr.ChangedFiles == 1 {
			short = a.tr("1件", "1 file")
		}
		metadata = append(metadata, detailLine{stats: &changeStats{short, pr.Added, pr.Deleted}, text: label})
	}
	if pr.MergeState != "" && pr.MergeState != "DRAFT" {
		metadata = append(metadata, detailLine{text: a.mergeState(pr.MergeState), fg: muted})
	}
	return metadata
}

func (a *app) secondaryMetadata(pr review.PR) []detailLine {
	var metadata []detailLine
	if !pr.UpdatedAt.IsZero() {
		metadata = append(metadata, detailLine{text: a.tr("更新 ", "Updated ") + pr.UpdatedAt.Local().Format("2006-01-02 15:04 MST"), fg: muted})
	}
	if len(pr.Labels) > 0 {
		metadata = append(metadata, detailLine{text: a.tr("ラベル  ", "Labels  ") + strings.Join(pr.Labels, " · "), fg: link})
	}
	if len(pr.Assignees) > 0 {
		metadata = append(metadata, detailLine{text: a.tr("担当者  @", "Assignees  @") + strings.Join(pr.Assignees, ", @"), fg: muted})
	}
	if len(metadata) > 0 {
		metadata = append([]detailLine{{}}, metadata...)
	}
	return metadata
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
