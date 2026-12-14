package reviewui

import (
	"context"
	"errors"
	"os/exec"
	"regexp"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

// Only display the status code from gh. Other diagnostics may include URLs
// and credentials, or describe a lower-level operation such as history reads.
var runsHTTPStatus = regexp.MustCompile(`\bHTTP [45][0-9]{2}\b`)

func (a *app) runsError(err error, width int) string {
	if err == nil {
		return ""
	}
	var detail, reason, short string
	switch {
	case errors.Is(err, review.ErrGitHubLogin):
		detail = a.tr("認証が必要です · gh auth login", "Sign in with gh auth login")
		reason, short = "gh auth login", a.tr("要認証", "Sign in")
	case errors.Is(err, review.ErrGitHubAccess):
		detail = a.tr("権限不足 · Actions の読み取り権限を確認", "Access denied · Check Actions read permission")
		reason, short = a.tr("権限不足", "Access denied"), a.tr("権限", "Denied")
	case errors.Is(err, review.ErrGitHubRepository):
		detail = a.tr("404 · 対象とアクセス権を確認", "404 · Check the resource and permissions")
		reason, short = a.tr("404 取得不可", "404 Not found"), "404"
	case errors.Is(err, review.ErrGitHubNetwork):
		detail = a.tr("GitHub に接続できません · 通信環境を確認", "GitHub unreachable · Check network")
		reason, short = a.tr("通信エラー", "Network error"), a.tr("通信", "Network")
	case errors.Is(err, context.DeadlineExceeded):
		reason, short = a.tr("タイムアウト", "Timeout"), a.tr("遅延", "Timeout")
	case errors.Is(err, exec.ErrNotFound):
		detail = a.tr("gh がありません · GitHub CLI を導入", "gh not found · Install GitHub CLI")
		reason, short = a.tr("gh 未導入", "gh not found"), a.tr("ghなし", "No gh")
	default:
		if status := runsHTTPStatus.FindString(err.Error()); status != "" {
			reason, short = status, status[len("HTTP "):]
		} else {
			reason, short = a.tr("取得失敗", "Fetch failed"), a.tr("失敗", "Failed")
		}
	}

	retry := a.tr("r 再試行", "r Retry")
	for _, cause := range []string{detail, reason, short} {
		if cause == "" {
			continue
		}
		line := cause + "  " + retry
		if screen.TextWidth(line+"  Esc") <= width {
			return line + "  Esc"
		}
		if screen.TextWidth(line) <= width {
			return line
		}
	}
	return retry
}
