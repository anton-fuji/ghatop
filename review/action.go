package review

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode"
)

var (
	// ErrActionInvalid means the local request cannot be submitted.
	ErrActionInvalid = errors.New("invalid Actions request")
	// ErrActionChanged means the original selection is no longer actionable.
	ErrActionChanged = errors.New("Actions target changed")
	// ErrActionUnknown means a submitted request may have reached GitHub.
	ErrActionUnknown = errors.New("Actions submission outcome unknown")
)

// ActionRequest is a snapshot taken before the user confirms a write.
// Dispatch targets a workflow and ref. Other actions target a run attempt.
type ActionRequest struct {
	Kind                     string // rerun, failed, job, cancel, dispatch
	RunID, JobID, WorkflowID int64
	Attempt                  int
	Ref                      string
	Inputs                   map[string]string
}

// RunAction rechecks the selected target without a cache and submits at most
// one POST. Never automatically retry a write, even after a network error.
func RunAction(ctx context.Context, view View, req ActionRequest) error {
	if view.Source != "github" || view.Validate() != nil {
		return ErrActionInvalid
	}
	prefix := "repos/" + view.Repo + "/actions/"
	if req.Kind == "dispatch" {
		if req.WorkflowID <= 0 || req.Ref == "" || len(req.Inputs) > 25 ||
			strings.IndexFunc(req.Ref, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
			return ErrActionInvalid
		}
		for key := range req.Inputs {
			if strings.TrimSpace(key) == "" || strings.IndexFunc(key, unicode.IsControl) >= 0 {
				return ErrActionInvalid
			}
		}
		payload, err := json.Marshal(struct {
			Ref    string            `json:"ref"`
			Inputs map[string]string `json:"inputs,omitempty"`
		}{req.Ref, req.Inputs})
		if err != nil {
			return err
		}
		return submitAction(ctx, fmt.Sprintf("%sworkflows/%d/dispatches", prefix, req.WorkflowID), payload)
	}
	if req.RunID <= 0 || req.Attempt <= 0 {
		return ErrActionInvalid
	}
	path := fmt.Sprintf("%sruns/%d/", prefix, req.RunID)
	switch req.Kind {
	case "rerun", "cancel":
		path += req.Kind
	case "failed":
		path += "rerun-failed-jobs"
	case "job":
		if req.JobID <= 0 {
			return ErrActionInvalid
		}
		job, err := LoadRepositoryJob(ctx, view, req.JobID)
		if err != nil {
			return err
		}
		if job.RunID != req.RunID || job.Status != "completed" || job.Conclusion == "skipped" ||
			(job.Attempt != 0 && job.Attempt != req.Attempt) {
			return ErrActionChanged
		}
		path = fmt.Sprintf("%sjobs/%d/rerun", prefix, req.JobID)
	default:
		return ErrActionInvalid
	}
	// The run ID is reused on rerun. Read the attempt last, just before POST.
	run, err := LoadRepositoryRun(ctx, view, req.RunID)
	if err != nil {
		return err
	}
	if run.Attempt != req.Attempt || (req.WorkflowID != 0 && run.WorkflowID != req.WorkflowID) {
		return ErrActionChanged
	}
	if req.Kind == "cancel" {
		switch run.Status {
		case "queued", "in_progress", "waiting", "pending", "requested":
		default:
			return ErrActionChanged
		}
	} else if run.Status != "completed" ||
		(req.Kind == "failed" && run.Conclusion != "failure" && run.Conclusion != "timed_out") {
		return ErrActionChanged
	}
	return submitAction(ctx, path, nil)
}

func submitAction(ctx context.Context, path string, payload []byte) error {
	args := []string{"api", path, "--method", "POST"}
	if payload != nil {
		args = append(args, "--input", "-")
	}
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Env = append(cmd.Environ(), "GH_PROMPT_DISABLED=1")
	cmd.WaitDelay = time.Second
	if payload != nil {
		cmd.Stdin = bytes.NewReader(payload)
	}
	var out, diag ghDiagnostic
	cmd.Stdout, cmd.Stderr = &out, &diag
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%w: %w", ErrActionUnknown, ctx.Err())
		}
		if limit := githubLimit(ctx, "core", diag.String(), out.buffer.Bytes()); limit != nil {
			return limit
		}
		detail := diag.String() + "\n" + limitResponse(out.buffer.Bytes())
		classified := githubReadError(err, detail)
		if status := githubStatus.FindStringSubmatch(detail); status != nil {
			switch {
			case status[1] == "409":
				return ErrActionChanged
			case status[1][0] == '4' && status[1] != "408":
				return classified
			}
		}
		if errors.Is(classified, ErrGitHubLogin) || errors.Is(classified, ErrGitHubAccess) || errors.Is(classified, ErrGitHubRepository) {
			return classified
		}
		return fmt.Errorf("%w: %w", ErrActionUnknown, classified)
	}
	return nil
}
