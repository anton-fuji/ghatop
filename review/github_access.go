package review

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

var (
	// ErrGitHubNetwork indicates an interrupted connection or failed DNS lookup.
	ErrGitHubNetwork = errors.New("GitHub network unavailable")
	// ErrGitHubTemporary indicates a retryable response from GitHub.
	ErrGitHubTemporary = errors.New("temporary GitHub error")
	// ErrGitHubLogin means the CLI requires valid credentials.
	ErrGitHubLogin = errors.New("GitHub login required")
	// ErrGitHubAccess indicates missing permissions, including SSO restrictions.
	ErrGitHubAccess = errors.New("GitHub access denied")
	// ErrGitHubRepository covers both missing and inaccessible repositories.
	ErrGitHubRepository = errors.New("GitHub repository unavailable")
)

type temporaryHTTPError struct{ status string }

func (e *temporaryHTTPError) Error() string { return "gh: HTTP " + e.status }
func (e *temporaryHTTPError) Unwrap() error { return ErrGitHubTemporary }

var githubStatus = regexp.MustCompile(`(?i)\bHTTP(?:/[0-9.]+)?(?: status)?[: ]+([45][0-9]{2})\b`)

// Classify only failed gh requests, after checking for throttling. Diagnostics
// can contain credentials and request URLs, so never forward them to the UI.
func githubReadError(err error, diagnostic string) error {
	if errors.Is(err, exec.ErrNotFound) {
		return exec.ErrNotFound
	}
	status := ""
	if m := githubStatus.FindStringSubmatch(diagnostic); m != nil {
		status = m[1]
	}
	lower := strings.ToLower(diagnostic)
	var exit *exec.ExitError
	switch {
	case status == "401", strings.Contains(lower, "bad credentials"),
		strings.Contains(lower, "requires authentication"), strings.Contains(lower, "not logged in"),
		strings.Contains(lower, "not authenticated"), errors.As(err, &exit) && exit.ExitCode() == 4:
		return ErrGitHubLogin
	case status == "403", strings.Contains(lower, "resource not accessible"),
		strings.Contains(lower, "insufficient scopes"), strings.Contains(lower, "forbidden"),
		strings.Contains(lower, "saml enforcement"):
		return ErrGitHubAccess
	case status == "404", strings.Contains(lower, "could not resolve to a repository"), strings.Contains(lower, "repository not found"):
		return ErrGitHubRepository
	case status == "408" || status == "500" || status == "502" || status == "503" || status == "504":
		return &temporaryHTTPError{status}
	case status != "":
		return fmt.Errorf("gh: HTTP %s", status)
	case strings.Contains(lower, "timeout"), strings.Contains(lower, "timed out"), strings.Contains(lower, "deadline exceeded"):
		return context.DeadlineExceeded
	case strings.Contains(lower, "no such host"), strings.Contains(lower, "network is unreachable"), strings.Contains(lower, "connection refused"), strings.Contains(lower, "connection reset"), strings.Contains(lower, "error connecting to"), strings.Contains(lower, "dial tcp"):
		return ErrGitHubNetwork
	case strings.Contains(lower, "gh auth login"):
		return ErrGitHubLogin
	default:
		return fmt.Errorf("gh: %w", err)
	}
}
