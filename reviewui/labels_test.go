package reviewui

import (
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestTabLabelsAtWidthBoundaries(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}}
	for _, tc := range []struct {
		width  int
		ja, en [4]string
	}{
		{22, [4]string{}, [4]string{}},
		{23, [4]string{"PR", "話", "差", "CI"}, [4]string{"PR", "Talk", "Diff", "CI"}},
		{34, [4]string{"概要", "会話", "差分", "CI"}, [4]string{"PR", "Talk", "Diff", "CI"}},
		{59, [4]string{"概要", "会話", "変更ファイル", "チェック"}, [4]string{"Overview", "Conversation", "Files changed", "Checks"}},
	} {
		for locale, want := range map[string][4]string{"ja": tc.ja, "en": tc.en} {
			a.View.Locale = locale
			if got := a.tabLabels(tc.width); got != want {
				t.Errorf("%s width %d: got %q, want %q", locale, tc.width, got, want)
			}
		}
	}
}

func TestMetadataLabels(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}}
	for _, tc := range []struct {
		locale      string
		count       int
		full, short string
	}{
		{"en", 0, "0 files changed", "0 files"},
		{"en", 1, "1 file changed", "1 file"},
		{"en", 2, "2 files changed", "2 files"},
		{"ja", 1, "1 ファイル変更", "1件"},
		{"ja", 2, "2 ファイル変更", "2件"},
	} {
		a.View.Locale = tc.locale
		line := a.metadata(review.PR{HasDiffStats: true, ChangedFiles: tc.count})[0]
		if line.text != tc.full || line.stats.shortLabel != tc.short {
			t.Errorf("%s: got %q, %q", tc.locale, line.text, line.stats.shortLabel)
		}
	}
	// Keep unfamiliar GitHub values readable in either language.
	for _, locale := range []string{"ja", "en"} {
		a.View.Locale = locale
		if a.mergeState("FUTURE") != "FUTURE" || a.reviewState("FUTURE") != "FUTURE" {
			t.Errorf("%s lost unknown GitHub state", locale)
		}
	}
}

func TestCheckAndReplayLabelsFollowLocale(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}, status: selectAnotherJob}
	checks := []review.Check{{State: review.Failing}, {State: review.Passing}, {Outcome: "skipped"}, {}}
	data := review.Replay{Duration: time.Minute}
	for _, c := range checks {
		data.Jobs = append(data.Jobs, review.ReplayJob{State: c.State, Outcome: c.Outcome, Finished: true})
	}
	a.replay.position = data.Duration
	for _, tc := range []struct{ notice, summary string }{
		{"{ } でジョブを選び直す", "1 失敗  /  1 成功  /  1 スキップ  /  1 不明"},
		{"{ } Select another failed job", "1 failed  /  1 passed  /  1 skipped  /  1 unknown"},
	} {
		if got := a.status.text(a.View.Locale); got != tc.notice {
			t.Errorf("notice: got %q, want %q", got, tc.notice)
		}
		if got := a.checkSummary(checks); got != tc.summary {
			t.Errorf("checks: got %q, want %q", got, tc.summary)
		}
		frame := replayFrameText(t, &a, data, 116, 18)
		for _, term := range strings.Split(tc.summary, "  /  ") {
			if !strings.Contains(frame, term) {
				t.Errorf("missing %q in replay: %s", term, frame)
			}
		}
		a.toggleLocale()
	}
}

func TestJobLogHintsFollowLocaleAndWidth(t *testing.T) {
	log := &jobLogView{targets: []review.CIFailure{{PRNumber: 42}}}
	a := app{
		Options: Options{View: review.DefaultView(), Agent: "demo"},
		jobLog:  log, pages: map[pageKey]pageData{log.key(): {log: review.JobLog{Lines: []string{"one"}}}},
	}
	for _, tc := range []struct{ locale, share string }{{"ja", "Space+c 共有"}, {"en", "Space+c Send"}} {
		a.View.Locale = tc.locale
		if got := a.jobLogHints(100); !strings.HasSuffix(got, "  "+tc.share) {
			t.Errorf("%s full hints: %s", tc.locale, got)
		}
		if got := a.jobLogHints(28); got != "jk / nN Esc  Space+c" {
			t.Errorf("%s compact hints: %s", tc.locale, got)
		}
	}
}
