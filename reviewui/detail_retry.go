package reviewui

import (
	"context"
	"errors"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

// Retry one transient read, only while its original page is visible. The PR
// poll and rate-limit schedules are independent of this short retry.
type detailRetry struct {
	key     pageKey
	due     time.Time
	retried bool
}

func (a *app) finishPage(key pageKey, data pageData, now time.Time) {
	if a.View.Source == "github" && data.err != nil && !a.poll.throttle(now, data.err) &&
		(errors.Is(data.err, context.DeadlineExceeded) || errors.Is(data.err, review.ErrGitHubNetwork) || errors.Is(data.err, review.ErrGitHubTemporary)) &&
		!(a.retry.key == key && a.retry.retried) {
		a.retry = detailRetry{key: key, due: now.Add(3 * time.Second)}
	} else {
		a.retry = detailRetry{}
	}
	a.storePage(key, data)
}

func (a *app) checkDetailRetry(now time.Time) {
	if a.retry == (detailRetry{}) {
		return
	}
	key, fetch := a.pageRequest()
	if fetch == nil || key != a.retry.key || a.poll.limited(now) {
		a.retry = detailRetry{}
		return
	}
	if a.retry.retried {
		return
	}
	if a.pages[key].err == nil {
		a.retry = detailRetry{}
		return
	}
	if !now.Before(a.retry.due) {
		delete(a.pages, key)
		a.retry = detailRetry{key: key, retried: true}
	}
}
