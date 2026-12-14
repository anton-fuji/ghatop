package main

import (
	"context"
	"errors"
	"fmt"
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
		return "", errors.New("Git is not installed")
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

func originError(err error, lang string) error {
	if lang == "ja" {
		if errors.Is(err, errNoGitRepository) {
			return errors.New("Gitリポジトリではありません。ghatop --repo OWNER/REPO または ghatop demo を実行してください")
		}
		return fmt.Errorf("%w (ghatop --repo OWNER/REPO または ghatop demo を実行してください)", err)
	}
	return fmt.Errorf("%w (use ghatop --repo OWNER/REPO or ghatop demo)", err)
}

func gitHubRepoFromURL(remote string) string {
	return review.GitHubRepoFromURL(remote)
}
