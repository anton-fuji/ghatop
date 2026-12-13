package reviewui

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func TestGitHubAccessGuidance(t *testing.T) {
	for _, tc := range []struct {
		err    error
		ja, en string
	}{
		{exec.ErrNotFound, "GitHub CLI を導入", "Install GitHub CLI"},
		{review.ErrGitHubLogin, "gh auth login", "gh auth login"},
		{review.ErrGitHubAccess, "権限を確認", "Check permissions"},
		{review.ErrGitHubRepository, "--repo・権限確認", "Check --repo, auth"},
	} {
		a := mouseApp()
		a.width, a.height = 32, 12
		a.View.Source = "github"
		prs := a.prs
		a.prs = nil
		loop := newEventLoop(a, nil, nil, nil)
		for _, firstLoad := range []bool{true, false} {
			loop.acceptRefresh(t.Context(), fetchResult{err: tc.err})
			for lang, want := range map[string]string{"ja": tc.ja, "en": tc.en} {
				a.View.Locale = lang
				var out strings.Builder
				if err := screen.NewRenderer(&out).Draw(a.frame()); err != nil {
					t.Fatal(err)
				}
				got := out.String()
				if !strings.Contains(got, want) || (firstLoad && !strings.Contains(got, "ghatop doctor")) || (!firstLoad && len(a.prs) != len(prs)) {
					t.Fatalf("first=%t missing %q or list in %q", firstLoad, want, got)
				}
			}
			loop.acceptRefresh(t.Context(), fetchResult{prs: prs})
			if a.refreshIssue != (refreshIssue{}) || a.refreshFailed || a.status != (message{}) {
				t.Fatal("stale error after recovery")
			}
		}
	}
}
