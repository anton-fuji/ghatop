package reviewui

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const minCIInterval = 15 * time.Second

func (opts Options) validateCI() error {
	if opts.RefreshInterval != 0 && opts.RefreshInterval < 5*time.Second {
		return errors.New("--refresh must be 0 or at least 5s")
	}
	if opts.RefreshInterval > 0 && opts.View.Source != "github" {
		return errors.New("--refresh requires a GitHub view")
	}
	if opts.WatchCI < 0 || opts.WatchCI > 0 && opts.WatchCI < minCIInterval {
		return fmt.Errorf("--watch-ci must be at least %s", minCIInterval)
	}
	if opts.AgentCommand != "" && opts.Agent != "" {
		return errors.New("choose either --agent or --agent-command")
	}
	if opts.AgentCommand != "" && opts.View.Source != "github" {
		return errors.New("--agent-command requires a GitHub view")
	}
	if opts.WatchCI > 0 && opts.Agent == "" && opts.AgentCommand == "" {
		return errors.New("--watch-ci requires --agent or --agent-command")
	}
	if opts.Agent != "" && opts.View.Source != "github" {
		return errors.New("--agent requires a GitHub view")
	}
	return nil
}

func (a *app) manualCI(ctx context.Context, results chan<- deliveryResult) {
	a.status = message{}
	if a.jobLog != nil && a.jobLog.repository && a.Agent == "auto" {
		a.status = message{"送信先を明示してください", "Specify a destination"}
		return
	}
	if a.Agent == "" {
		a.ciStatus = message{"--agent または --agent-command で起動", "Start with --agent or --agent-command"}
		return
	}
	if reason := a.failureSelectionIssue(); reason != (message{}) {
		// PR replacement already has a persistent selection hint in the footer.
		if a.jobLog != nil && a.jobLog.repository {
			a.status = reason
		} else if !a.prReplaced {
			a.ciStatus = reason
		}
		return
	}
	failures := a.selectedFailures()
	if len(failures) == 0 {
		if a.jobLog != nil {
			a.ciStatus = message{"ジョブを確認してから共有できます", "Wait for the job log or retry before sharing"}
			return
		}
		a.ciStatus = message{"選択中に失敗ジョブがありません", "No failed jobs in the selection"}
		return
	}
	a.queueRoutes(failures, true)
	a.dispatchRoute(ctx, results)
}
