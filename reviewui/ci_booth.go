package reviewui

import (
	"fmt"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) commentary(workflow review.Workflow) string {
	if failed, skipped, ok := skippedLeg(workflow.Jobs); ok {
		return fmt.Sprintf(a.tr("%s に赤旗。バトン先の %s はスキップ。", "Red flag at %s. Next leg %s was skipped."), failed.Name, skipped.Name)
	}
	firstFailure := ""
	pending, passed, skipped, unknown := 0, 0, 0, 0
	for _, job := range workflow.Jobs {
		switch {
		case job.State == review.Failing:
			if firstFailure == "" {
				firstFailure = job.Name
			}
		case strings.EqualFold(job.Outcome, "skipped"):
			skipped++
		case job.State == review.Passing:
			passed++
		case job.State == review.Pending:
			pending++
		default:
			unknown++
		}
	}
	switch {
	case firstFailure != "":
		return fmt.Sprintf(a.tr("%s に赤旗。ここが最初の観戦ポイント。", "Red flag at %s. That's the replay to watch."), firstFailure)
	case pending > 0:
		return fmt.Sprintf(a.tr("まだレース中。%d ジョブの結果待ち。", "Still on the track. %d jobs without a finish time."), pending)
	case unknown > 0:
		return fmt.Sprintf(a.tr("速報がまだ届いていない区間が %d あります。", "The booth is missing results for %d legs."), unknown)
	case passed > 0 && skipped > 0:
		return fmt.Sprintf(a.tr("%d ジョブがゴール、%d ジョブは出走見送り。", "%d jobs finished. %d stayed on the bench."), passed, skipped)
	case passed > 0:
		return fmt.Sprintf(a.tr("%d/%d ジョブ完走。ゴールで拍手。", "%d/%d jobs across the line. Cue the applause."), passed, len(workflow.Jobs))
	default:
		return a.tr("実況席は準備完了。走るジョブを待っています。", "The booth is ready. Waiting for a job to take the track.")
	}
}

func skippedLeg(jobs []review.Job) (review.Job, review.Job, bool) {
	failing := map[string]review.Job{}
	for _, job := range jobs {
		if job.State == review.Failing {
			failing[job.ID] = job
		}
	}
	for _, job := range jobs {
		if !strings.EqualFold(job.Outcome, "skipped") {
			continue
		}
		for _, need := range job.Needs {
			if failed, ok := failing[need]; ok {
				return failed, job, true
			}
		}
	}
	return review.Job{}, review.Job{}, false
}

func (a *app) boothLines(workflow review.Workflow, width int) []detailLine {
	var lines []detailLine
	for _, job := range boothHighlights(workflow.Jobs) {
		mark, color := jobMark(job)
		label := mark + " " + screen.TailText(job.Name, width-2)
		lines = append(lines, detailLine{text: label, fg: color, bold: true})
	}
	for _, row := range screen.WrapWords(a.commentary(workflow), width) {
		lines = append(lines, detailLine{text: row, fg: ink})
	}
	return lines
}

func boothHighlights(jobs []review.Job) []review.Job {
	if failed, skipped, ok := skippedLeg(jobs); ok {
		return []review.Job{failed, skipped}
	}
	for _, job := range jobs {
		if job.State == review.Failing {
			return []review.Job{job}
		}
	}
	return nil
}
