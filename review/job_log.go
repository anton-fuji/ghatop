package review

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxJobLogBytes  = 8 << 20
	maxJobLogLines  = 2500
	maxJobLineBytes = 4096
)

// JobLog holds displayable lines and the best available location of the first failed step.
type JobLog struct {
	Lines      []string
	FailedLine int // Zero-based within Lines, or -1 if no failure could be located.
	FailedStep string
	Truncated  bool
}

type jobLogStep struct {
	Name, Conclusion string
	Number           int
	StartedAt        time.Time `json:"started_at"`
	CompletedAt      time.Time `json:"completed_at"`
}

// ReadJobLog retrieves an individual Actions job's log, or a local demo log.
func ReadJobLog(ctx context.Context, view View, check Check) (JobLog, error) {
	if view.Source == "demo" {
		return demoJobLog(check), nil
	}
	owner, repository, ok := strings.Cut(view.Repo, "/")
	if view.Source != "github" || !ok || !validName(owner) || !validName(repository) ||
		check.RunID <= 0 || check.JobID <= 0 {
		return JobLog{}, fmt.Errorf("Actions job log is unavailable")
	}

	endpoint := fmt.Sprintf("repos/%s/actions/jobs/%d", view.Repo, check.JobID)
	metadata, limited, _, err := readJobLogEndpoint(ctx, endpoint, 512<<10, false)
	if err != nil {
		return JobLog{}, fmt.Errorf("read Actions job: %w", err)
	}
	if limited {
		return JobLog{}, fmt.Errorf("Actions job metadata exceeds the size limit")
	}
	var job struct {
		ID    int64
		RunID int64 `json:"run_id"`
		Steps []jobLogStep
	}
	if err := json.Unmarshal(metadata, &job); err != nil {
		return JobLog{}, fmt.Errorf("decode Actions job: %w", err)
	}
	if job.ID != check.JobID || job.RunID != check.RunID {
		return JobLog{}, fmt.Errorf("Actions job no longer matches the selected run")
	}

	data, limited, err := readRawJobLog(ctx, endpoint+"/logs")
	if err != nil {
		return JobLog{}, fmt.Errorf("read Actions job log: %w", err)
	}
	failed := firstFailedStep(job.Steps)
	log := formatJobLog(string(data), failed, limited)
	if limited && log.FailedLine < 0 && failed.Number > 0 {
		// A long transcript can exceed the download limit before reaching the
		// failure. In that case, request the failed step on its own.
		stepLog, _, err := readRawJobLog(ctx, fmt.Sprintf("%s/steps/%d/logs", endpoint, failed.Number),
			"-H", "X-GitHub-Api-Version: 2026-03-10")
		if err == nil && len(stepLog) != 0 {
			log = formatJobLog(string(stepLog), failed, true)
			if len(log.Lines) > 0 && log.FailedLine < 0 {
				log.FailedLine = 0
			}
		}
	}
	return log, nil
}

func readRawJobLog(ctx context.Context, endpoint string, flags ...string) ([]byte, bool, error) {
	data, limited, diagnostic, err := readJobLogEndpoint(ctx, endpoint, maxJobLogBytes, true, flags...)
	if err != nil && strings.Contains(diagnostic, "unknown flag: --allow-escape-sequences") {
		data, limited, _, err = readJobLogEndpoint(ctx, endpoint, maxJobLogBytes, false, flags...)
	}
	return data, limited, err
}

func readJobLogEndpoint(ctx context.Context, endpoint string, limit int, rawLog bool, flags ...string) ([]byte, bool, string, error) {
	commandCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	args := append([]string{"api", endpoint}, flags...)
	if rawLog {
		// gh protects raw responses from terminal escape sequences. Its stdout is
		// a pipe here, and we sanitize log lines before returning them.
		args = append(args, "--allow-escape-sequences")
	}
	cmd := exec.CommandContext(commandCtx, "gh", args...)
	cmd.Env = append(cmd.Environ(), "GH_PROMPT_DISABLED=1")
	cmd.WaitDelay = time.Second
	var stderr jobLogDiagnostic
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, false, "", err
	}
	if err := cmd.Start(); err != nil {
		return nil, false, "", err
	}
	stop := context.AfterFunc(commandCtx, func() { _ = stdout.Close() })
	defer stop()
	data, readErr := io.ReadAll(io.LimitReader(stdout, int64(limit)+1))
	limited := len(data) > limit
	if readErr != nil || limited {
		cancel()
	}
	waitErr := cmd.Wait()
	if err := ctx.Err(); err != nil {
		return nil, false, "", err
	}
	if readErr != nil {
		return nil, false, stderr.String(), readErr
	}
	if limited {
		return data[:limit], true, stderr.String(), nil
	}
	return data, false, stderr.String(), waitErr
}

type jobLogDiagnostic struct{ buffer bytes.Buffer }

func (d *jobLogDiagnostic) Write(p []byte) (int, error) {
	_, _ = d.buffer.Write(p[:min(len(p), 4096-d.buffer.Len())])
	return len(p), nil
}

func (d *jobLogDiagnostic) String() string { return d.buffer.String() }

func firstFailedStep(steps []jobLogStep) jobLogStep {
	var first jobLogStep
	for _, step := range steps {
		if checkState(step.Conclusion) == Failing && (first.Conclusion == "" || step.Number < first.Number) {
			first = step
		}
	}
	return first
}

func formatJobLog(raw string, failed jobLogStep, truncated bool) JobLog {
	failedName := strings.TrimSpace(cleanJobLogLine(failed.Name))
	var n int
	var hasTimestamps bool
	group, firstInStep, annotatedError := -1, -1, -1
	for line := range strings.Lines(raw) {
		at, text := jobLogLine(line)
		hasTimestamps = hasTimestamps || !at.IsZero()
		inStep := !at.IsZero() && !failed.StartedAt.IsZero() && !at.Before(failed.StartedAt) &&
			(failed.CompletedAt.IsZero() || at.Before(failed.CompletedAt.Add(time.Second)))
		if group < 0 && failedName != "" && (at.IsZero() || failed.StartedAt.IsZero() || inStep) {
			if label, ok := strings.CutPrefix(text, "##[group]"); ok && strings.TrimSpace(label) == failedName {
				group = n
			}
		}
		if firstInStep < 0 && inStep {
			firstInStep = n
		}
		if annotatedError < 0 && strings.HasPrefix(text, "##[error]") {
			annotatedError = n
		}
		n++
	}

	failedLine := group
	if failedLine < 0 {
		failedLine = firstInStep
	}
	if failedLine < 0 && (failed.StartedAt.IsZero() || !hasTimestamps) {
		failedLine = annotatedError
	}
	start := max(0, n-maxJobLogLines)
	if failedLine >= 0 && failedLine < start {
		start = max(0, failedLine-maxJobLogLines/4)
	}
	end := min(n, start+maxJobLogLines)

	result := JobLog{
		Lines: make([]string, 0, end-start), FailedLine: -1,
		FailedStep: trimJobLogLine(failedName),
		Truncated:  truncated || start > 0 || end < n,
	}
	if failedLine >= start && failedLine < end {
		result.FailedLine = failedLine - start
	}
	index := 0
	for line := range strings.Lines(raw) {
		if index >= end {
			break
		}
		if index >= start {
			_, value := jobLogLine(line)
			unexpanded := trimJobLogLine(value)
			expanded := strings.ReplaceAll(unexpanded, "\t", "    ")
			display := trimJobLogLine(expanded)
			result.Truncated = result.Truncated || len(unexpanded) != len(value) || len(display) != len(expanded)
			result.Lines = append(result.Lines, display)
		}
		index++
	}
	return result
}

func jobLogLine(raw string) (time.Time, string) {
	text := cleanJobLogLine(strings.TrimRight(raw, "\r\n"))
	if value, content, ok := strings.Cut(text, " "); ok && len(value) >= len("2006-01-02T15:04:05Z") {
		if at, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return at, content
		}
	}
	return time.Time{}, text
}

func trimJobLogLine(text string) string {
	if len(text) <= maxJobLineBytes {
		return text
	}
	limit := maxJobLineBytes - len("…")
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit] + "…"
}

var jobLogEscape = regexp.MustCompile(`\x1b(?:\[[0-?]*[ -/]*[@-~]|[\]PX^_][^\x07\x1b]*(?:\x07|\x1b\\)|[ -/]*[0-~])`)

func cleanJobLogLine(text string) string {
	return strings.Map(func(r rune) rune {
		if r != '\t' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) {
			return -1
		}
		return r
	}, jobLogEscape.ReplaceAllString(text, ""))
}

func demoJobLog(check Check) JobLog {
	lines := []string{
		"Set up job",
		"Check out the repository",
		"Run " + cleanJobLogLine(check.Name),
	}
	log := JobLog{Lines: lines, FailedLine: -1}
	switch check.State {
	case Failing:
		log.FailedLine, log.FailedStep = len(lines)-1, lines[len(lines)-1]
		log.Lines = append(log.Lines,
			"=== RUN   TestListFilters",
			"    filters_test.go:24: got 3 results, want 2",
			"--- FAIL: TestListFilters (0.01s)",
			"##[error]Process completed with exit code 1.",
			"Post job cleanup",
		)
	case Pending:
		log.Lines = append(log.Lines, "Waiting for the job to complete")
	default:
		log.Lines = append(log.Lines, "Process completed with exit code 0.", "Post job cleanup")
	}
	return log
}
