package reviewui

func (a *app) openCIState() error {
	if a.AgentCommand != "" {
		label, err := a.notifications.OpenCommand(a.View.Repo, a.View.Scope, a.AgentCommand)
		if err != nil {
			return err
		}
		a.Agent = label
		return nil
	}
	return a.notifications.Open(a.View.Repo, a.View.Scope, a.Agent)
}

func (a *app) resumeManual() {
	interrupted, canceled := a.notifications.ResumeManual(a.prs)
	if interrupted {
		a.status = message{"前回の送信結果は未確認 · 必要なら手動再送", "Previous delivery unconfirmed · resend manually if needed"}
	}
	if canceled {
		a.ciStatus = message{"CIまたは宛先変更 · 再送中止", "CI or destination changed · retry canceled"}
	}
}
