package review

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func runGitHubRead(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	var stderr ghDiagnostic
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	bucket := "graphql"
	if args[0] == "api" {
		bucket = "core"
	}
	if err != nil || bucket == "graphql" {
		if limit := githubLimit(ctx, bucket, stderr.String(), out); limit != nil {
			return nil, limit
		}
	}
	if err != nil {
		if len(args) > 1 && args[0] == "pr" && args[1] == "list" && stderr.String() != "" {
			line, _, _ := strings.Cut(stderr.String(), "\n")
			return nil, fmt.Errorf("gh: %s", strings.TrimSpace(line))
		}
		return nil, fmt.Errorf("gh: %w", err)
	}
	return out, nil
}

type ghDiagnostic struct{ buffer bytes.Buffer }

func (d *ghDiagnostic) Write(p []byte) (int, error) {
	_, _ = d.buffer.Write(p[:min(len(p), 4096-d.buffer.Len())])
	return len(p), nil
}

func (d *ghDiagnostic) String() string { return d.buffer.String() }
