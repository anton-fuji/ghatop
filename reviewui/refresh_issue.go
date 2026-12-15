package reviewui

import (
	"context"
	"errors"
	"os/exec"
	"strings"

	"github.com/anton-fuji/ghatop/review"
)

// The empty list can show a diagnosis and a hint. After a successful
// snapshot keep the PRs visible and fit the remedy into the footer.
type refreshIssue struct {
	title, hint message
}

func describeRefreshIssue(err error) refreshIssue {
	var issue refreshIssue
	switch {
	case err == nil:
		return issue
	case errors.Is(err, context.DeadlineExceeded):
		issue.title = message{"応答がありません", "Request timed out"}
		issue.hint = message{"タイムアウト", "Timeout"}
	case errors.Is(err, review.ErrGitHubNetwork):
		issue.title = message{"GitHub に接続できません", "GitHub unreachable"}
		issue.hint = message{"通信環境を確認", "Check network"}
	case errors.Is(err, review.ErrGitHubTemporary):
		cause := err.Error()
		if i := strings.LastIndex(cause, "HTTP "); i >= 0 {
			cause = cause[i:]
		}
		issue.hint = message{cause, cause}
	case errors.Is(err, exec.ErrNotFound):
		issue.title = message{"gh が見つかりません", "gh not found"}
		issue.hint = message{"GitHub CLI を導入", "Install GitHub CLI"}
	case errors.Is(err, review.ErrGitHubLogin):
		issue.title = message{"GitHub の認証が必要", "Sign in to GitHub"}
		issue.hint = message{"gh auth login", "gh auth login"}
	case errors.Is(err, review.ErrGitHubAccess):
		issue.title = message{"アクセス権限が不足", "Access denied"}
		issue.hint = message{"権限を確認", "Check permissions"}
	case errors.Is(err, review.ErrGitHubRepository):
		issue.title = message{"リポジトリ取得不可", "Repository unavailable"}
		issue.hint = message{"--repo・権限確認", "Check --repo, auth"}
	default:
		cause := strings.TrimPrefix(err.Error(), "gh: ")
		issue.hint = message{cause, cause}
	}
	return issue
}

func (a *app) refreshRemedy() message {
	if a.lastRefresh.IsZero() && a.refreshIssue.title != (message{}) {
		return message{"ghatop doctor", "ghatop doctor"}
	}
	return a.refreshIssue.hint
}

// Resolve the key at draw time so a config reload also updates existing errors.
func (a *app) statusText() string {
	text := a.label(a.status)
	if a.refreshFailed && a.status == a.refreshRemedy() {
		return a.retryHint() + " · " + text
	}
	return text
}
