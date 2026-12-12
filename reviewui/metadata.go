package reviewui

import (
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
		label, short := a.changedFileLabels(pr.ChangedFiles)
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
