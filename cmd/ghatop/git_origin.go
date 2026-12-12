package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

var errNoGitRepository = errors.New("no Git repository found")

func detectGitHubOrigin() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	run := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		return cmd.Output()
	}
	output, err := run("remote", "get-url", "origin")
	if errors.Is(err, exec.ErrNotFound) {
		return "", errNoGitRepository
	}
	if err != nil {
		_, repoErr := run("rev-parse", "--git-dir")
		var exit *exec.ExitError
		switch {
		case ctx.Err() != nil:
			return "", fmt.Errorf("read Git origin: %w", ctx.Err())
		case errors.As(repoErr, &exit) && strings.Contains(string(exit.Stderr), "not a git repository"):
			return "", errNoGitRepository
		case repoErr != nil:
			return "", fmt.Errorf("inspect Git repository: %w", repoErr)
		default:
			return "", errors.New("cannot read Git remote origin")
		}
	}
	name := gitHubRepoFromURL(strings.TrimRight(string(output), "\r\n"))
	if name == "" {
		return "", errors.New("Git remote origin is not a supported GitHub URL")
	}
	return name, nil
}

func originError(err error) error {
	return fmt.Errorf("%w (use ghatop github --repo OWNER/REPO or ghatop demo)", err)
}

func gitHubRepoFromURL(remote string) string {
	var path string
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
			return ""
		}
		host, port := strings.ToLower(u.Hostname()), u.Port()
		switch u.Scheme {
		case "https":
			if host != "github.com" || (port != "" && port != "443") {
				return ""
			}
		case "ssh":
			if !((host == "github.com" && (port == "" || port == "22")) ||
				(host == "ssh.github.com" && port == "443")) {
				return ""
			}
		default:
			return ""
		}
		path = u.EscapedPath()
	} else {
		address, repoPath, ok := strings.Cut(remote, ":")
		// In GitHub's SCP form, the SSH user appears before the host.
		host := strings.TrimPrefix(address, "git@")
		if !ok || !strings.EqualFold(host, "github.com") {
			return ""
		}
		path = repoPath
	}
	path = strings.TrimPrefix(path, "/")
	path = strings.TrimSuffix(path, "/")
	name := strings.TrimSuffix(path, ".git")
	view := review.DefaultView()
	view.Source, view.Repo, view.Scope = "github", name, "all"
	if view.Validate() != nil {
		return ""
	}
	return name
}
