package reviewui

import (
	"github.com/anton-fuji/ghatop/review"
)

type message struct{ ja, en string }

func (m message) text(locale string) string {
	if locale == "ja" {
		return m.ja
	}
	return m.en
}

func (a *app) tr(ja, en string) string { return (message{ja, en}).text(a.View.Locale) }

func stateLabel(a *app, filter review.Filter) string {
	switch filter {
	case review.Failing:
		return a.tr("失敗", "failed")
	case review.Passing:
		return a.tr("成功", "passed")
	case review.Pending:
		return a.tr("未確定", "pending")
	default:
		return a.tr("すべて", "all")
	}
}

func (a *app) sourceLabel() string {
	if a.View.Source == "demo" {
		return a.tr("ghatop  [デモ]", "ghatop  [Demo]")
	}
	if a.View.Source == "github" {
		return "ghatop / " + a.View.Repo
	}
	return "ghatop / " + a.View.Source
}
