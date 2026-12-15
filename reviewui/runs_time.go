package reviewui

import (
	"fmt"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/screen"
)

func actionDuration(row actionsview.Row, now time.Time, width int) string {
	running := row.Status == "in_progress"
	if row.Duration == nil || running && row.Started.IsZero() {
		return "—"
	}
	d := row.Duration(now)
	if d <= 0 && !running {
		return "—"
	}
	prefix := ""
	if running {
		prefix = "◷ "
	}
	h, m, s := d/time.Hour, d/time.Minute%60, d/time.Second%60
	var parts []string
	if h > 0 {
		parts = append(parts, fmt.Sprintf("%dh", h))
	}
	if m > 0 {
		parts = append(parts, fmt.Sprintf("%dm", m))
	}
	if s > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%ds", s))
	}
	// Drop spaces before dropping precision on narrow terminals.
	label := prefix + strings.Join(parts, " ")
	if screen.TextWidth(label) > width {
		label = strings.ReplaceAll(label, " ", "")
	}
	return screen.TailText(label, width)
}

func ageUnit(age time.Duration) time.Duration {
	switch {
	case age >= 24*time.Hour:
		return 24 * time.Hour
	case age >= time.Hour:
		return time.Hour
	case age >= time.Minute:
		return time.Minute
	default:
		return time.Second
	}
}

func (a *app) actionAge(start, now time.Time) string {
	if start.IsZero() {
		return "—"
	}
	age := max(0, now.Sub(start))
	unit := ageUnit(age)
	format := a.tr("%d秒前", "%ds ago")
	switch unit {
	case 24 * time.Hour:
		format = a.tr("%d日前", "%dd ago")
	case time.Hour:
		format = a.tr("%d時間前", "%dh ago")
	case time.Minute:
		format = a.tr("%d分前", "%dm ago")
	}
	return fmt.Sprintf(format, age/unit)
}
