package review

import (
	"bytes"
	"context"
	"os/exec"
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
		return nil, githubReadError(err, stderr.String()+"\n"+limitResponse(out))
	}
	return out, nil
}

type ghDiagnostic struct{ buffer bytes.Buffer }

func (d *ghDiagnostic) Write(p []byte) (int, error) {
	_, _ = d.buffer.Write(p[:min(len(p), 4096-d.buffer.Len())])
	return len(p), nil
}

func (d *ghDiagnostic) String() string { return d.buffer.String() }
