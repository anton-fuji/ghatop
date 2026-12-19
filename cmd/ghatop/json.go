package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

const (
	jsonJobLimit    = 100
	jsonLogLimit    = 5
	jsonLineLimit   = 80
	jsonLogBytes    = 32 << 10
	jsonOutputLimit = 2 << 20
)

const reportUsage = `Usage:
  ghatop runs --json [--run ID] [--repo OWNER/REPO]
  ghatop status --json [--run ID] [--repo OWNER/REPO]
  ghatop failures --json [--run ID] [--repo OWNER/REPO]
  ghatop logs (--failed | --job ID) [--json] [--run ID] [--repo OWNER/REPO]

Reads the latest 30 Actions runs, or a specific run or job by ID.
runs lists workflow runs with titles and run numbers. status --run also lists jobs.
failures and logs --failed include jobs that failed while a run is still in progress.
Only logs reads log text, which can contain sensitive or untrusted content.
logs defaults to plain text for pagers (up to 5 jobs, 2,500 lines each).
JSON: schema_version 1, up to 100 jobs or 5 log excerpts (80 lines / 32 KiB each).
Check truncated before assuming all jobs and lines were included.
`

type reportOptions struct {
	command      string
	view         review.View
	runID, jobID int64
	failed       bool
	textLogs     bool
}

// Keep the public wire format independent of upstream GitHub and UI types.
type actionsReport struct {
	SchemaVersion int         `json:"schema_version"`
	Command       string      `json:"command"`
	Repo          string      `json:"repo"`
	Truncated     bool        `json:"truncated"`
	Runs          []runReport `json:"runs"`
}

type runReport struct {
	RunID      int64       `json:"run_id"`
	WorkflowID int64       `json:"workflow_id"`
	Workflow   string      `json:"workflow"`
	RunNumber  int64       `json:"run_number,omitempty"`
	Title      string      `json:"title,omitempty"`
	StartedAt  time.Time   `json:"started_at,omitzero"`
	UpdatedAt  time.Time   `json:"updated_at,omitzero"`
	Attempt    int         `json:"attempt"`
	Branch     string      `json:"branch"`
	HeadSHA    string      `json:"head_sha"`
	Event      string      `json:"event"`
	Status     string      `json:"status"`
	Conclusion string      `json:"conclusion"`
	URL        string      `json:"url"`
	Jobs       []jobReport `json:"jobs,omitzero"`
}

type jobReport struct {
	JobID      int64      `json:"job_id"`
	Name       string     `json:"name"`
	Attempt    int        `json:"attempt"`
	Status     string     `json:"status"`
	Conclusion string     `json:"conclusion"`
	URL        string     `json:"url"`
	Log        *logReport `json:"log,omitempty"`
}

type logReport struct {
	FailedStep string   `json:"failed_step"`
	Location   string   `json:"location,omitempty"`
	FirstLine  int      `json:"first_line"`
	StepOnly   bool     `json:"step_only"`
	Truncated  bool     `json:"truncated"`
	Lines      []string `json:"lines"`
}

func idFlag(fs *flag.FlagSet, name string, dst *int64) {
	fs.Func(name, "positive decimal ID", func(value string) error {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n <= 0 {
			return errors.New("expected a positive decimal ID")
		}
		*dst = n
		return nil
	})
}

func runReportCommand(out io.Writer, command string, args []string) error {
	opts := reportOptions{command: command, view: review.DefaultView(), failed: command == "failures"}
	opts.view.Source, opts.view.Scope = "github", "all"
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	enabled := flags.Bool("json", false, "write JSON to stdout")
	flags.StringVar(&opts.view.Repo, "repo", "", "GitHub owner/repo")
	idFlag(flags, "run", &opts.runID)
	switch command {
	case "logs":
		flags.BoolVar(&opts.failed, "failed", false, "only failed jobs")
		idFlag(flags, "job", &opts.jobID)
	case "runs", "status", "failures":
	default:
		return errors.New(reportUsage)
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, err = io.WriteString(out, reportUsage)
			return err
		}
		return err
	}
	opts.textLogs = command == "logs" && !*enabled
	if flags.NArg() != 0 || (command != "logs" && !*enabled) || (command == "logs" && !opts.failed && opts.jobID == 0) {
		return errors.New(reportUsage)
	}
	explicit := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "repo" {
			explicit = true
		}
	})
	if !explicit {
		repo, err := detectGitHubOrigin()
		if err != nil {
			return fmt.Errorf("%w (use --repo OWNER/REPO)", err)
		}
		opts.view.Repo = repo
	}
	if err := opts.view.Validate(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	report, err := opts.report(ctx)
	if err != nil {
		return err
	}
	// Finish all reads before touching stdout so a later error cannot leave
	// a plausible but incomplete report in an agent's pipe.
	if opts.textLogs {
		return writeLogText(out, report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	if len(data)+1 > jsonOutputLimit {
		return errors.New("JSON exceeds 2 MiB; narrow the selection with --run or --job")
	}
	_, err = out.Write(append(data, '\n'))
	return err
}

func (opts reportOptions) targets(ctx context.Context) ([]review.RepositoryRun, *review.RepositoryJob, error) {
	var selected *review.RepositoryJob
	if opts.jobID > 0 {
		job, err := review.LoadRepositoryJob(ctx, opts.view, opts.jobID)
		if err != nil {
			return nil, nil, err
		}
		if opts.runID != 0 && opts.runID != job.RunID {
			return nil, nil, errors.New("job does not belong to the requested run")
		}
		opts.runID = job.RunID
		selected = &job
	}
	if opts.runID != 0 {
		run, err := review.LoadRepositoryRun(ctx, opts.view, opts.runID)
		if err != nil {
			return nil, nil, err
		}
		return []review.RepositoryRun{run}, selected, nil
	}
	runs, err := review.RecentRuns(ctx, opts.view)
	return runs, nil, err
}

func actionable(outcome string, state review.Filter) bool {
	switch strings.ToLower(outcome) {
	case "cancelled", "action_required", "stale":
		return false
	}
	return state == review.Failing
}

func (opts reportOptions) report(ctx context.Context) (actionsReport, error) {
	result := actionsReport{SchemaVersion: 1, Command: opts.command, Repo: opts.view.Repo, Runs: []runReport{}}
	host := os.Getenv("GH_HOST")
	if host == "" {
		host = "github.com"
	}
	origin, err := url.Parse("https://" + host)
	if err != nil || origin.Host != host || origin.Hostname() == "" {
		return result, errors.New("invalid GH_HOST")
	}
	runs, selected, err := opts.targets(ctx)
	if err != nil {
		return result, err
	}
	remaining := jsonJobLimit
	if opts.command == "logs" {
		remaining = jsonLogLimit
	}
	for _, run := range runs {
		if opts.failed && selected != nil && !actionable(selected.Conclusion, selected.State()) {
			continue
		}
		// A running workflow has no conclusion even when a job has already failed.
		active := run.Status == "in_progress" && run.Conclusion == ""
		if opts.failed && selected == nil && !active && !actionable(run.Conclusion, run.State()) {
			continue
		}
		if remaining == 0 {
			result.Truncated = true
			break
		}
		entry := runReport{
			RunID: run.ID, WorkflowID: run.WorkflowID, Workflow: run.Name, Attempt: run.Attempt,
			Branch: run.Branch, HeadSHA: run.HeadSHA, Event: run.Event,
			Status: run.Status, Conclusion: run.Conclusion,
			URL: fmt.Sprintf("%s/%s/actions/runs/%d", origin, opts.view.Repo, run.ID),
		}
		// Keep the v1 status/failures/logs schemas unchanged. The runs
		// command never expands jobs, even when selecting a single run.
		if opts.command == "runs" {
			entry.RunNumber, entry.Title = run.Number, run.Title
			entry.StartedAt, entry.UpdatedAt = run.Started, run.Updated
		}
		if opts.command == "runs" || opts.command == "status" && opts.runID == 0 {
			result.Runs = append(result.Runs, entry)
			continue
		}
		var jobs []review.RepositoryJob
		if selected != nil {
			jobs = []review.RepositoryJob{*selected}
		} else {
			jobs, err = review.LoadRunJobs(ctx, opts.view, run.ID)
			if err != nil {
				return result, err
			}
		}
		included := []jobReport{}
		for _, job := range jobs {
			if opts.failed && !actionable(job.Conclusion, job.State()) {
				continue
			}
			if remaining == 0 {
				result.Truncated = true
				break
			}
			item := jobReport{
				JobID: job.ID, Name: job.Name, Attempt: job.Attempt,
				Status: job.Status, Conclusion: job.Conclusion,
				URL: fmt.Sprintf("%s/job/%d", entry.URL, job.ID),
			}
			if opts.command == "logs" {
				log, err := review.ReadJobLog(ctx, opts.view, review.Check{RunID: run.ID, JobID: job.ID, State: job.State(), Outcome: job.Conclusion})
				if err != nil {
					return result, err
				}
				if opts.textLogs {
					item.Log = &logReport{FirstLine: log.OmittedBefore + 1, StepOnly: log.StepOnly, Truncated: log.Truncated, Lines: log.Lines}
				} else {
					item.Log = logExcerpt(log)
					result.Truncated = result.Truncated || item.Log.Truncated
				}
			}
			included = append(included, item)
			remaining--
		}
		if opts.failed && active && len(included) == 0 {
			continue
		}
		entry.Jobs = included
		result.Runs = append(result.Runs, entry)
	}
	return result, nil
}

// Anchor the bounded window to the first diagnostic in the failed step.
// If the job succeeded or has no diagnostic, show its tail.
func logExcerpt(log review.JobLog) *logReport {
	n := len(log.Lines)
	focus := log.FailedLine
	for i := max(0, focus); i < n; i++ {
		if review.IsJobLogError(log.Lines[i]) {
			focus = i
			break
		}
	}
	if focus < 0 || focus >= n {
		focus = max(0, n-1)
	}
	start := max(0, min(n-jsonLineLimit, focus-jsonLineLimit/4))
	end := min(n, start+jsonLineLimit)
	size := 0
	for _, line := range log.Lines[start:end] {
		size += len(line) + 1
	}
	for size > jsonLogBytes && end-start > 1 {
		if focus-start > end-1-focus {
			size -= len(log.Lines[start]) + 1
			start++
		} else {
			end--
			size -= len(log.Lines[end]) + 1
		}
	}
	result := &logReport{
		FailedStep: log.FailedStep, FirstLine: log.OmittedBefore + start + 1, StepOnly: log.StepOnly,
		Truncated: log.Truncated || start != 0 || end != n, Lines: append([]string{}, log.Lines[start:end]...),
	}
	if n > 0 {
		result.Location = review.JobLogLocation(log.Lines[focus])
		if result.Location != "" {
			return result
		}
	}
	for _, line := range result.Lines {
		if location := review.JobLogLocation(line); location != "" {
			result.Location = location
			break
		}
	}
	return result
}
