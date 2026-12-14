package review

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Replay is a snapshot of the latest workflow attempt. Duration includes
// initial queue time when job creation timestamps are available.
type Replay struct {
	Jobs     []ReplayJob
	Duration time.Duration
}

// ReplayJob represents one concrete job, including one member of a matrix.
// Start and End are offsets within Replay.Duration. A running job ends at
// the snapshot time. A skipped or untimed terminal job has only an end marker.
type ReplayJob struct {
	Name              string
	Start, End        time.Duration
	State             Filter
	Outcome           string
	Started, Finished bool
}

type actionsReplayJob = RepositoryJob

// LoadReplay fetches job timings independently of workflow YAML and logs.
// Demo runs use a deterministic schedule instead of contacting GitHub.
func LoadReplay(ctx context.Context, view View, workflow Workflow) (Replay, error) {
	if view.Source == "demo" {
		return demoReplay(workflow), nil
	}
	jobs, err := LoadRunJobs(ctx, view, workflow.RunID)
	if err != nil {
		return Replay{}, err
	}
	return replaySnapshot(jobs, time.Now()), nil
}

func replaySnapshot(jobs []actionsReplayJob, now time.Time) Replay {
	var attempt int
	for _, job := range jobs {
		attempt = max(attempt, job.Attempt)
	}
	var origin, end time.Time
	names := make(map[string]int)
	// Partial reruns can leave checks from an earlier attempt on the PR.
	for i, job := range jobs {
		if job.Attempt != attempt {
			continue
		}
		jobs[i].Name = reportLabel(cleanJobLogLine(job.Name))
		names[jobs[i].Name]++
		for _, t := range []time.Time{job.Created, job.Started, job.Completed} {
			if !t.IsZero() && (origin.IsZero() || t.Before(origin)) {
				origin = t
			}
			if t.After(end) {
				end = t
			}
		}
		if !job.finished() && now.After(end) {
			end = now
		}
	}
	var replay Replay
	if !origin.IsZero() {
		replay.Duration = end.Sub(origin)
	}
	for _, job := range jobs {
		if job.Attempt != attempt {
			continue
		}
		name := job.Name
		if name == "" || names[name] > 1 {
			name = fmt.Sprintf("%s #%d", first(name, "Job"), job.ID)
		}
		item := ReplayJob{
			Name:     name,
			State:    checkState(job.Conclusion),
			Outcome:  strings.ToLower(first(job.Conclusion, job.Status)),
			Finished: job.finished(),
		}
		item.Started = !job.Started.IsZero() && item.Outcome != "skipped" &&
			job.Status != "queued" && job.Status != "waiting" && (!item.Finished || !job.Completed.IsZero())
		if item.Started || item.Finished {
			item.End = replay.Duration
			if !job.Completed.IsZero() {
				item.End = job.Completed.Sub(origin)
			}
			item.Start = item.End
			if item.Started {
				item.Start = job.Started.Sub(origin)
				if item.Start > item.End {
					item.Start, item.Started = item.End, false
				}
			}
		}
		replay.Jobs = append(replay.Jobs, item)
	}
	return replay
}

func (job RepositoryJob) finished() bool {
	return job.Status == "completed" || job.Conclusion != "" || !job.Completed.IsZero()
}

// Demo workflows are listed in dependency order. Jobs at the same stage
// overlap, and a blocked downstream job never receives a runtime bar.
func demoReplay(workflow Workflow) Replay {
	var replay Replay
	done := make(map[string]time.Duration)
	pending := make(map[string]bool)
	for _, job := range workflow.Jobs {
		item := ReplayJob{Name: job.Name, State: job.State, Outcome: strings.ToLower(job.Outcome)}
		blocked := false
		for _, id := range job.Needs {
			item.Start = max(item.Start, done[id])
			blocked = blocked || pending[id]
		}
		item.Started = !blocked && item.Outcome != "skipped"
		item.Finished = !blocked && job.State != Pending
		item.End = item.Start
		if item.Started {
			d := 8 * time.Second
			switch {
			case job.State == Failing || job.State == Pending:
				d = 32 * time.Second
			case job.ID == "prepare":
				d = 5 * time.Second
			case strings.Contains(job.Name, "unit"):
				d = 17 * time.Second
			}
			item.End += d
		}
		done[job.ID], pending[job.ID] = item.End, !item.Finished
		replay.Duration = max(replay.Duration, item.End)
		replay.Jobs = append(replay.Jobs, item)
	}
	return replay
}
