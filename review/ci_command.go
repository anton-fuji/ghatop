package review

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"time"
)

// SendCommandFailures delivers the same sanitized job metadata as Herdr,
// without prompt text. Only the explicitly configured executable is run.
// The receiving process must exit 75 only if it has accepted nothing.
func SendCommandFailures(ctx context.Context, executable, repo string, failures []CIFailure) error {
	if len(failures) == 0 {
		return nil
	}
	if !filepath.IsAbs(executable) {
		return errors.New("agent executable requires an absolute path")
	}
	data, err := ciReportJSON(repo, failures)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, executable)
	cmd.Stdin = bytes.NewReader(append(data, '\n'))
	cmd.WaitDelay = time.Second
	// Leave stdout and stderr disconnected from the TUI. A failed adapter
	// may echo sensitive report fields in its output.
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := cmd.Wait(); err != nil {
		if ctx.Err() == nil && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 75 {
			return ErrAgentBusy
		}
		// Once started the adapter may have forwarded the report before failing.
		return ErrDeliveryUnknown
	}
	return nil
}
