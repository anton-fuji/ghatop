package reviewui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/anton-fuji/ghatop/internal/notification"
	"github.com/anton-fuji/ghatop/review"
)

type deliveryResult = notification.Result

const maxParallelRoutes = notification.MaxParallel

func (a *app) routeLabel(pr review.PR) string {
	agent, status := a.notifications.Route(pr.Number)
	if agent == "" {
		return a.tr("宛先未確定", "No unique agent")
	}
	label := "Codex " + agent
	if text := a.tr(status.JA, status.EN); text != "" {
		label += " · " + text
	}
	return label
}

func (a *app) updateRoutes(result fetchResult) {
	recovered := a.notifications.UpdateRoutes(a.prs, result.agents, result.routeErr)
	a.recovered = nil
	for _, n := range recovered {
		a.recovered = append(a.recovered, fmt.Sprintf("#%d", n))
	}
	if result.routeErr != nil {
		a.ciStatus = message{"宛先を取得できません · " + result.routeErr.Error(), "Agent discovery failed · " + result.routeErr.Error()}
	} else {
		a.ciStatus = message{fmt.Sprintf("担当確定 %d/%d", len(result.agents), len(a.prs)), fmt.Sprintf("Agents matched %d/%d", len(result.agents), len(a.prs))}
	}
}

func (a *app) queueRoutes(failures []review.CIFailure, manual bool) {
	skip := a.notifications.Queue(failures, manual)
	switch skip.Reason {
	case notification.PinnedElsewhere:
		a.ciStatus = message{fmt.Sprintf("#%d 宛先変更 · 手動で再確認", skip.PR), fmt.Sprintf("#%d Destination changed · check before sending", skip.PR)}
	case notification.NoAgent:
		a.ciStatus = message{fmt.Sprintf("#%d 宛先未確定 · 未送信", skip.PR), fmt.Sprintf("#%d No unique agent · not sent", skip.PR)}
	}
}

func (a *app) dispatchRoute(ctx context.Context, results chan<- deliveryResult) {
	agent, skip := a.notifications.Dispatch(ctx, a.prs, results)
	switch {
	case agent != "":
		a.ciStatus = message{"送信中 · " + agent, "Sending · " + agent}
	case skip.Reason == notification.DestinationChanged:
		a.ciStatus = message{"宛先変更 · 未送信", "Destination changed · not sent"}
	case skip.Reason == notification.PRChanged:
		a.ciStatus = message{"PR変更 · 未送信", "PR changed · not sent"}
	}
}

func (a *app) finishRoute(result deliveryResult) {
	report, ok := a.notifications.Finish(result)
	if !ok {
		return
	}
	status := message{report.Status.JA, report.Status.EN}
	receipt := status
	if result.Err == nil {
		receipt = message{"通知を受理", "Agent notified"}
	}
	a.activity.delivery(report.Failures, receipt)
	if a.Agent != "auto" {
		count := report.Count
		if result.Err == nil {
			status = message{fmt.Sprintf("失敗 %d 件を共有", count), fmt.Sprintf("Sent %d failed checks", count)}
			if count == 1 {
				status.en = "Sent 1 failed check"
			}
		} else if errors.Is(result.Err, review.ErrAgentBusy) && report.Manual {
			status = message{"宛先が作業中 · 共有を順番待ち", "Agent busy · delivery queued"}
		} else if errors.Is(result.Err, review.ErrDeliveryUnknown) {
			status = message{"CI共有を確認できません · 必要なら手動再送", "CI delivery unconfirmed · resend manually if needed"}
		}
		a.ciStatus = message{status.ja + " · " + result.Agent, status.en + " · " + result.Agent}
		return
	}
	label := fmt.Sprintf("#%d · %s · ", report.PR, result.Agent)
	a.ciStatus = message{label + status.ja, label + status.en}
}

func (a *app) deliveryNotice() string {
	status := a.ciStatus.text(a.View.Locale)
	if len(a.recovered) == 0 {
		return status
	}
	recovered := strings.Join(a.recovered, ", ") + a.tr(" CI復旧", " CI recovered")
	if status != "" {
		recovered += " · " + status
	}
	return recovered
}
