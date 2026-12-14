package reviewui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestRunsErrorFromGitHub(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
[ "$1" = api ] || exit 1
echo "gh: private-diagnostic $DIAGNOSTIC" >&2
exit 1
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	a := app{Options: Options{View: review.DefaultView()}}
	a.View.Source, a.View.Repo, a.View.Scope = "github", "team/project", "all"
	for _, tc := range []struct {
		diagnostic, ja, en string
	}{
		{"HTTP 401", "gh auth login", "gh auth login"},
		{"HTTP 403", "権限不足", "Access denied"},
		{"HTTP 404", "404", "404"},
		{"HTTP 503", "HTTP 503", "HTTP 503"},
		{"HTTP 507", "HTTP 507", "HTTP 507"},
		{"dial tcp: lookup github.com: no such host", "通信エラー", "Network error"},
		{"TLS handshake timeout", "タイムアウト", "Timeout"},
		{"other error", "取得失敗", "Fetch failed"},
	} {
		t.Run(tc.diagnostic, func(t *testing.T) {
			t.Setenv("DIAGNOSTIC", tc.diagnostic)
			_, err := review.RecentRuns(t.Context(), a.View)
			_, jobsErr := review.LoadRunJobs(t.Context(), a.View, 17)
			if err == nil || jobsErr == nil {
				t.Fatal("expected gh failure")
			}
			for lang, want := range map[string]string{"ja": tc.ja, "en": tc.en} {
				a.View.Locale = lang
				for _, width := range []int{16, 26, 38, 96} {
					got := a.runsError(err, width)
					retry := a.tr("r 再試行", "r Retry")
					if fromJobs := a.runsError(jobsErr, width); fromJobs != got {
						t.Errorf("jobs and runs disagree: %q / %q", fromJobs, got)
					}
					if screen.TextWidth(got) > width || !strings.Contains(got, retry) || got == retry ||
						strings.Contains(got, "private-diagnostic") || width == 26 && !strings.Contains(got, want) {
						t.Errorf("%s width=%d, err=%v: %q", lang, width, err, got)
					}
				}
			}
		})
	}
	t.Setenv("PATH", t.TempDir())
	_, err := review.RecentRuns(t.Context(), a.View)
	if got := a.runsError(err, 26); !strings.Contains(got, "gh") {
		t.Errorf("missing gh: %v: %q", err, got)
	}
	if got := a.runsError(errors.New("private diagnostic"), 96); strings.Contains(got, "private") {
		t.Errorf("unexpected raw diagnostic: %q", got)
	}
}
