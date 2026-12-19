package reviewui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Search the current PR body independently of the PR-list filter. Each view
// emits hits in reading order as it lays out its rows, including hidden rows.
type detailSearch struct {
	query         string
	hits          []detailHit
	index         int
	step          int
	width, height int
	job, failure  string
}

type detailHit struct {
	row int
	job string
}

func (a *app) localSearchEnabled() bool {
	return a.detailFocus && a.jobLog == nil && !a.titleOpen && !a.runs.open &&
		(a.tab == conversationTab || a.tab == filesTab || a.tab == checksTab)
}

func (a *app) localSearchCaption() string {
	switch a.tab {
	case conversationTab:
		return a.tr("会話内を検索", "Find in conversation")
	case filesTab:
		return a.tr("差分内を検索", "Find in diff")
	default:
		return a.tr("ジョブを検索", "Find jobs")
	}
}

func (a *app) localSearchStatus() string {
	s := &a.local
	if len(s.hits) == 0 || s.index < 0 {
		return a.tr("一致なし", "No matches") + "  /" + s.query
	}
	return fmt.Sprintf("%d/%d  %s  /%s", s.index+1, len(s.hits), a.scopeKeys().hints("n/N"), s.query)
}

func (s *detailSearch) add(row int, name, job string) {
	if s.query != "" && strings.Contains(strings.ToLower(name), s.query) {
		s.hits = append(s.hits, detailHit{row, job})
	}
}

// A soft wrap can split a word. Match the original line once and jump to
// the row where the match starts. WrapWords may remove spaces between rows.
func (s *detailSearch) wrapped(row int, line string, parts []string) {
	if s.query == "" {
		return
	}
	line = strings.ToLower(strings.ReplaceAll(line, "\t", "    "))
	pos := strings.Index(line, s.query)
	if pos < 0 {
		return
	}
	for i, part := range parts {
		part = strings.ToLower(part)
		end := max(0, strings.Index(line, part)) + len(part)
		if pos < end || i == len(parts)-1 {
			s.hits = append(s.hits, detailHit{row: row + i})
			return
		}
		line = line[end:]
		pos -= end
	}
}

// Move only on a new search, n/N, or reflow. A clock tick must never undo j/k.
func (s *detailSearch) reveal(top *int, height, width int) {
	n := len(s.hits)
	if n == 0 {
		s.index = -1
		return
	}
	prior := s.index
	switch {
	case s.job != "" && s.step == 0:
		// Keep the same job if an asynchronous refresh reorders the list.
		s.index = slices.IndexFunc(s.hits, func(hit detailHit) bool { return hit.job == s.job })
		if s.index < 0 {
			return
		}
	case s.index < 0:
		s.index = slices.IndexFunc(s.hits, func(hit detailHit) bool { return hit.row >= *top })
		if s.index < 0 {
			s.index = 0
		}
	default:
		s.index = (s.index + s.step + n) % n
	}
	if s.step == 0 && prior == s.index && s.width == width && s.height == height {
		return
	}
	s.step, s.width, s.height = 0, width, height
	s.job = s.hits[s.index].job
	revealRow(top, max(0, s.hits[s.index].row), height)
}

func (s *detailSearch) onRow(row int) bool {
	return s.index >= 0 && s.index < len(s.hits) && s.hits[s.index].row == row
}

func (s *detailSearch) onJob(job string) bool {
	return job != "" && s.index >= 0 && s.index < len(s.hits) && s.hits[s.index].job == job
}

func (s *detailSearch) rowStyle(row int, normal screen.Style) screen.Style {
	if s.onRow(row) {
		return style(ink, runSelectionBG, true)
	}
	return normal
}

// The provisional job IDs in the rollup are positional. Pin the concrete
// failure so a refresh cannot redirect Enter, open or copy to a new job.
func (a *app) revealSearchJob(workflow review.Workflow, top *int, height, width int) {
	s := &a.local
	if s.step == 0 && s.failure != "" {
		s.job = a.chosenCheckID(workflow)
		if s.job == "" {
			s.index = -1
			return
		}
	}
	choose := s.job == "" || s.step != 0
	s.reveal(top, height, width)
	if !choose {
		return
	}
	s.failure = ""
	if s.index < 0 {
		return
	}
	for _, j := range a.checkJobs(workflow) {
		if s.onJob(j.id) {
			s.failure = j.failures[0].Key()
			for _, f := range j.failures {
				if f.Key() == a.checkChoice {
					s.failure = a.checkChoice
					break
				}
			}
			return
		}
	}
}
