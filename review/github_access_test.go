package review

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestGitHubReadAccessFailures(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		want         error
	}{
		{"missing", "", exec.ErrNotFound},
		{"not authenticated", `echo "To get started with GitHub CLI, please run: gh auth login" >&2;exit 1`, ErrGitHubLogin},
		{"exit code", "exit 4", ErrGitHubLogin},
		{"expired", `echo "HTTP 401: Bad credentials" >&2;exit 1`, ErrGitHubLogin},
		{"access", `echo "HTTP 403" >&2;exit 1`, ErrGitHubAccess},
		{"scopes", `echo "GraphQL: Resource not accessible by integration" >&2;exit 1`, ErrGitHubAccess},
		{"missing repo", `echo "HTTP 404" >&2;exit 1`, ErrGitHubRepository},
		{"private", `echo '{"errors":[{"message":"Could not resolve to a Repository with the name owner/private"}]}';exit 1`, ErrGitHubRepository},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.script == "" {
				t.Setenv("PATH", t.TempDir())
			} else {
				fakeGitHubCLI(t, "echo 'secret-value' >&2\n"+tc.script)
			}
			_, err := fetchGitHub(t.Context(), View{Repo: "team/project", Scope: "all"})
			if !errors.Is(err, tc.want) || strings.Contains(err.Error(), "secret-value") {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestGitHubReadSanitizesUnknownDiagnostics(t *testing.T) {
	for _, tc := range []struct{ diagnostic, want string }{
		{"HTTP 503: sensitive input", "gh: HTTP 503"},
		{"sensitive input", "gh: exit status 1"},
	} {
		fakeGitHubCLI(t, "echo '"+tc.diagnostic+"' >&2;exit 1")
		_, err := fetchGitHub(t.Context(), View{Repo: "team/project", Scope: "all"})
		if err == nil || err.Error() != tc.want {
			t.Errorf("got %v, want %s", err, tc.want)
		}
	}
}
