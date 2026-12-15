package review

import (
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
	Lines                        []string
	Conclusion                   string // Verified conclusion of a completed Actions job, if available.
	FailedLine                   int    // Zero-based within Lines, or -1 if no failure could be located.
	FailedStep                   string
	Truncated                    bool
	OmittedBefore, OmittedAfter  int   // Complete lines outside the displayed window in the downloaded data.
	DownloadLimited              bool  // Additional output beyond the byte limit has unknown length.
	StepOnly                     bool  // Line numbers are relative to the failed step.
	BaselineRunID, BaselineJobID int64 // Only set for a log comparison.
}

// State returns the job's result, independent of error markers in the log text.
func (log JobLog) State() Filter { return checkState(log.Conclusion) }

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
		ID         int64
		RunID      int64 `json:"run_id"`
		Status     string
		Conclusion string
		Steps      []jobLogStep
	}
	if err := json.Unmarshal(metadata, &job); err != nil {
		return JobLog{}, fmt.Errorf("decode Actions job: %w", err)
	}
	if job.ID != check.JobID || job.RunID != check.RunID {
		return JobLog{}, fmt.Errorf("Actions job no longer matches the selected run")
	}

	actual := Check{State: checkState(job.Conclusion), Outcome: job.Conclusion}
	// A stale failure must not enable a report when the job is still
	// running or GitHub has not returned a final conclusion.
	if check.ReportableFailure() && (!actual.ReportableFailure() || job.Status != "" && job.Status != "completed") {
		return JobLog{}, fmt.Errorf("Actions job no longer matches the selected failure")
	}

	data, limited, err := readRawJobLog(ctx, endpoint+"/logs")
	if err != nil {
		return JobLog{}, fmt.Errorf("read Actions job log: %w", err)
	}
	failed := firstFailedStep(job.Steps)
	log := formatJobLog(string(data), failed, limited)
	if limited && failed.Number > 0 && !log.hasFailureOutput() {
		// The prefix may contain the step heading but end before its error.
		stepLog, stepLimited, err := readRawJobLog(ctx, fmt.Sprintf("%s/steps/%d/logs", endpoint, failed.Number),
			"-H", "X-GitHub-Api-Version: 2026-03-10")
		if ctx.Err() != nil {
			return JobLog{}, ctx.Err()
		}
		if _, blocked := RateLimitReset(err); blocked {
			return JobLog{}, err
		}
		if err == nil && len(stepLog) != 0 {
			log = formatJobLog(string(stepLog), failed, stepLimited)
			log.StepOnly, log.Truncated = true, true
			if len(log.Lines) > 0 && log.FailedLine < 0 {
				log.FailedLine = 0
			}
		}
	}
	if job.Status == "completed" {
		log.Conclusion = job.Conclusion
	}
	return log, nil
}

func (log JobLog) hasFailureOutput() bool {
	if log.FailedLine < 0 {
		return false
	}
	for _, line := range log.Lines[log.FailedLine:] {
		if IsJobLogError(line) {
			return true
		}
	}
	return false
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
	var stderr ghDiagnostic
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
	if waitErr != nil {
		if limit := githubLimit(ctx, "core", stderr.String(), data); limit != nil {
			return nil, false, "", limit
		}
		waitErr = githubReadError(waitErr, stderr.String())
	}
	return data, false, stderr.String(), waitErr
}

func firstFailedStep(steps []jobLogStep) jobLogStep {
	var first jobLogStep
	for _, step := range steps {
		if checkState(step.Conclusion) == Failing && (first.Conclusion == "" || step.Number < first.Number) {
			first = step
		}
	}
	return first
}

// IsJobLogError recognizes explicit CI runner and test failure markers.
// Use the same markers for choosing the window and navigating inside it.
func IsJobLogError(line string) bool {
	line = strings.TrimLeft(line, " \t")
	return strings.HasPrefix(line, "##[error]") || strings.HasPrefix(line, "::error::") || strings.HasPrefix(line, "::error ") ||
		strings.HasPrefix(line, "--- FAIL:") || line == "FAIL" || strings.HasPrefix(line, "FAIL\t") || strings.HasPrefix(line, "FAIL    ") ||
		strings.HasPrefix(line, "panic:") || strings.HasPrefix(line, "Error:") || strings.HasPrefix(line, "error:") || strings.HasPrefix(line, "fatal:")
}

func formatJobLog(raw string, failed jobLogStep, truncated bool) JobLog {
	failedName := strings.TrimSpace(cleanJobLogLine(failed.Name))
	var n int
	var hasTimestamps bool
	group, firstInStep := -1, -1
	firstError, lastError, lastLocation := -1, -1, -1
	for line := range strings.Lines(raw) {
		at, text := jobLogLine(line)
		hasTimestamps = hasTimestamps || !at.IsZero()
		inStep := !at.IsZero() && !failed.StartedAt.IsZero() && !at.Before(failed.StartedAt) &&
			(failed.CompletedAt.IsZero() || at.Before(failed.CompletedAt.Add(time.Second)))
		if group < 0 && failedName != "" && (at.IsZero() || failed.StartedAt.IsZero() || inStep) {
			if label, ok := strings.CutPrefix(text, "##[group]"); ok && strings.TrimSpace(label) == failedName {
				group = n
				firstError, lastError, lastLocation = -1, -1, -1
			}
		}
		if firstInStep < 0 && inStep {
			firstInStep = n
			if group < 0 {
				firstError, lastError, lastLocation = -1, -1, -1
			}
		}
		if inStep || at.IsZero() || failed.StartedAt.IsZero() {
			switch {
			case IsJobLogError(text):
				if firstError < 0 {
					firstError = n
				}
				lastError = n
			case firstError < 0 && (group >= 0 || firstInStep >= 0) && JobLogLocation(text) != "":
				// Some compilers emit a location without an Actions error annotation.
				lastLocation = n
			}
		}
		n++
	}

	if firstError < 0 && lastLocation >= 0 {
		firstError, lastError = lastLocation, lastLocation
	}
	failedLine := group
	if failedLine < 0 {
		failedLine = firstInStep
	}
	if failedLine < 0 && (failed.StartedAt.IsZero() || !hasTimestamps) {
		failedLine = firstError
	}
	start := max(0, n-maxJobLogLines)
	if failedLine >= 0 && failedLine < start {
		start = max(0, failedLine-maxJobLogLines/4)
	}
	// Prefer the failing step's diagnostics to a distant heading. Retain
	// the first and last marker together if they fit, otherwise follow the
	// last one with generous context for the preceding trace.
	if lastError >= start+maxJobLogLines {
		start = min(n-maxJobLogLines, lastError-3*maxJobLogLines/4)
		if lastError-firstError < maxJobLogLines {
			start = min(start, firstError)
		}
	}
	end := min(n, start+maxJobLogLines)

	result := JobLog{
		Lines: make([]string, 0, end-start), FailedLine: -1,
		FailedStep:      trimJobLogLine(failedName),
		Truncated:       truncated || start > 0 || end < n,
		DownloadLimited: truncated,
		OmittedBefore:   start, OmittedAfter: n - end,
	}
	if failedLine < start {
		failedLine = firstError
		if failedLine < start {
			failedLine = lastError
		}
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
