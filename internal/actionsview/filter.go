package actionsview

import (
	"path"
	"strconv"
	"strings"
)

var actionAliases = map[string]string{
	"success": "成功", "failure": "失敗", "cancelled": "キャンセル", "skipped": "スキップ",
	"in_progress": "実行中", "queued": "待機中", "timed_out": "タイムアウト",
}

func (row Row) matches(terms []string) bool {
	if len(terms) == 0 {
		return true
	}
	result := row.Conclusion
	if result == "" {
		result = row.Status
	}
	// Avoid formatting or normalizing unrelated columns for field filters.
	contains := func(s, value string) bool { return strings.Contains(strings.ToLower(s), value) }
	statusMatches := func(value string) bool {
		return contains(result, value) || strings.Contains(actionAliases[result], value)
	}
	var number string
	if row.Number > 0 {
		number = strconv.FormatInt(row.Number, 10)
	}
	for _, term := range terms {
		field, value, qualified := strings.Cut(term, ":")
		if !qualified {
			field = ""
		}
		switch field {
		case "workflow", "job":
			if !contains(row.Name, value) {
				return false
			}
		case "branch":
			// A qualified branch must match the whole ref. Keep unqualified
			// words fuzzy so "main" still finds "main-old".
			if match, _ := path.Match(value, row.Branch); row.Branch == "" || !match {
				return false
			}
		case "title":
			if !contains(row.Title, value) {
				return false
			}
		case "sha":
			if row.HeadSHA == "" || !strings.HasPrefix(strings.ToLower(row.HeadSHA), value) {
				return false
			}
		case "run":
			if number == "" || number != strings.TrimPrefix(value, "#") {
				return false
			}
		case "status":
			if !statusMatches(value) {
				return false
			}
		default:
			if strings.HasPrefix(term, "#") && number != "" {
				if term[1:] != number {
					return false
				}
				continue
			}
			if !contains(row.Name, term) && !contains(row.Branch, term) &&
				!statusMatches(term) && !contains(row.Event, term) &&
				!contains(row.Title, term) && !contains(row.HeadSHA, term) && !strings.Contains(number, term) {
				return false
			}
		}
	}
	return true
}

// A refresh may hide a row through a changed conclusion or the 30-run limit.
// Never silently retarget an action to the replacement row.
func (l *list) filter(id int64, refresh bool) {
	terms := strings.Fields(l.Query)
	for i, t := range terms {
		// Qualified refs follow Git's case-sensitive naming. Free text remains fuzzy.
		if field, value, ok := strings.Cut(t, ":"); ok && strings.EqualFold(field, "branch") {
			terms[i] = "branch:" + value
		} else {
			terms[i] = strings.ToLower(t)
		}
	}
	l.Rows = l.Rows[:0]
	l.Index = 0
	found := false
	for _, row := range l.all {
		if !row.matches(terms) {
			continue
		}
		if row.ID == id {
			l.Index = len(l.Rows)
			found = true
		}
		l.Rows = append(l.Rows, row)
	}
	// Cancelling a search restores its original ID, even if the preview
	// disappeared during a refresh. No ID means no safe target to restore.
	if refresh && id != 0 {
		l.Missing = !found
	}
}
