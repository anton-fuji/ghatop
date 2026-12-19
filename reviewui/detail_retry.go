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
	if key.tab == filesTab && key.pr == a.selected && data.err == nil {
		a.restoreFile(data.files)
	}
	// The job can finish while its log is open. Only a successful read for
	// the pinned Actions job may resolve the pending check used for sharing.
	if v := a.jobLog; v != nil && v.repository && key == v.key() && data.err == nil {
		check := &v.targets[v.index].Check
		if state := data.log.State(); check.State == review.Pending && state != review.Pending {
			check.State, check.Outcome = state, data.log.Conclusion
		}
	}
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
