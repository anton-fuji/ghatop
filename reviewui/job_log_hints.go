package reviewui

import "github.com/anton-fuji/ghatop/screen"

func (a *app) jobLogHints(width int) string {
	keys := a.tr("jk スクロール  / 検索  n/N 次/前  Esc 戻る", "jk Scroll  / Find  n/N Match  Esc Back")
	if width < 65 {
		keys = "jk / nN Esc"
	}
	if len(a.jobLog.Errors) > 0 {
		keys = a.tr("jk スクロール  [e ]e エラー  / 検索  n/N 次/前  Esc 戻る", "jk Scroll  [e ]e Errors  / Find  n/N Match  Esc Back")
		if screen.TextWidth(keys)+14 > width {
			keys = "jk [e ]e / nN Esc"
		}
	}
	data, loaded := a.pages[a.jobLog.key()]
	switch {
	case !loaded:
		keys = a.tr("Esc 戻る", "Esc Back")
	case data.err != nil:
		keys = a.tr("r 再試行  Esc 戻る", "r Retry  Esc Back")
	case len(data.log.Lines) == 0:
		keys = a.tr("r 再取得  Esc 戻る", "r Reload  Esc Back")
	}
	if a.jobLog.repository {
		if a.Agent != "" && a.canSendRunLog() {
			share := "  " + a.sendHint()
			if screen.TextWidth(keys+share) > width-4 {
				share = "  " + shortcut(sendCI)
			}
			if screen.TextWidth(keys+share) <= width-4 {
				keys += share
			}
		}
		if loaded && data.err == nil && len(data.log.Lines) > 0 && screen.TextWidth(keys)+10 <= width {
			keys += "  o/y"
		}
		return keys
	}
	if loaded && data.err == nil && len(data.log.Lines) > 0 {
		if a.jobLog.original != nil {
			keys = a.tr("jk 移動  / 検索  n/N 次/前  r 再比較  Esc ログ", "jk Scroll  / Find  n/N Match  r Compare  Esc Log")
			if screen.TextWidth(keys) > width-4 {
				keys = "jk / nN r Esc"
			}
		} else {
			more := a.tr("  gd 比較  gf 開く", "  gd Compare  gf Edit")
			if screen.TextWidth(keys+more) <= width-4 {
				keys += more
			} else if width >= 30 {
				keys = "jk [e ]e / nN gd gf Esc"
			}
		}
	}
	if len(a.jobLog.targets) > 1 && a.jobLog.original == nil {
		if screen.TextWidth(keys)+5 > width-4 && width >= 30 {
			keys = "jk [e ]e / gd gf Esc"
		}
		keys += "  [ ]"
	}
	if a.Agent != "" && loaded && data.err == nil {
		share := "  " + a.sendHint()
		if screen.TextWidth(keys+share) > width-4 {
			share = "  " + shortcut(sendCI)
		}
		if screen.TextWidth(keys+share) > width-4 && len(a.jobLog.Errors) > 0 && a.jobLog.original == nil {
			keys = "jk / gd gf Esc"
			if width >= 41 {
				keys = "jk [e ]e / gd gf Esc"
			}
			if len(a.jobLog.targets) > 1 {
				keys += " [ ]"
			}
		}
		if screen.TextWidth(keys+share) <= width-4 {
			keys += share
		}
	}
	return keys
}
