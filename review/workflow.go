package review

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"path"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Job struct {
	ID, Name string
	Needs    []string
	State    Filter
	Outcome  string
	Checks   []Check // Concrete job attempts represented by this node.
}

type Workflow struct {
	Name     string
	RunID    int64
	Jobs     []Job
	HasGraph bool
}

func actionRunID(repo, target string) int64 {
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return 0
	}
	pieces := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(pieces) < 5 || !strings.EqualFold(pieces[0]+"/"+pieces[1], repo) ||
		pieces[2] != "actions" || pieces[3] != "runs" {
		return 0
	}
	id, _ := strconv.ParseInt(pieces[4], 10, 64)
	return max(0, id)
}

// WorkflowRuns groups rollup checks by run. A custom PR source can supply complete workflows.
func (pr PR) WorkflowRuns() []Workflow {
	if pr.Workflows != nil {
		return pr.Workflows
	}
	type group struct {
		run  int64
		name string
	}
	var workflows []Workflow
	byRun := map[group]int{}
	for _, check := range pr.Checks {
		key := group{run: check.RunID}
		if key.run == 0 {
			key.name = check.Workflow
		}
		index, ok := byRun[key]
		if !ok {
			index = len(workflows)
			byRun[key] = index
			workflows = append(workflows, Workflow{Name: check.Workflow, RunID: check.RunID})
		}
		workflows[index].Jobs = append(workflows[index].Jobs, Job{
			ID: fmt.Sprintf("@check:%d", len(workflows[index].Jobs)), Name: check.Name, State: check.State, Outcome: check.Outcome,
			Checks: []Check{check},
		})
	}
	return workflows
}

// LoadWorkflow adds dependencies from the workflow file at the recorded run revision.
func LoadWorkflow(ctx context.Context, repo string, workflow Workflow) (Workflow, error) {
	owner, repository, ok := strings.Cut(repo, "/")
	if !ok || !validName(owner) || !validName(repository) || workflow.RunID <= 0 {
		return workflow, fmt.Errorf("invalid workflow run")
	}
	prefix := "repos/" + repo
	data, err := exec.CommandContext(ctx, "gh", "api", fmt.Sprintf("%s/actions/runs/%d", prefix, workflow.RunID)).Output()
	if err != nil {
		return workflow, fmt.Errorf("read Actions run: %w", err)
	}
	var run struct {
		Path, Name, Event string
		HeadSHA           string                                `json:"head_sha"`
		PullRequests      []struct{ Base struct{ SHA string } } `json:"pull_requests"`
	}
	if err := json.Unmarshal(data, &run); err != nil {
		return workflow, err
	}
	file, _, _ := strings.Cut(run.Path, "@")
	if !validWorkflowPath(file) {
		return workflow, fmt.Errorf("workflow file path unavailable")
	}
	revision := run.HeadSHA
	if run.Event == "pull_request_target" {
		if len(run.PullRequests) == 0 {
			return workflow, fmt.Errorf("base revision unavailable")
		}
		revision = run.PullRequests[0].Base.SHA
	}
	if !commitSHA(revision) {
		return workflow, fmt.Errorf("workflow revision unavailable")
	}
	endpoint := prefix + "/contents/.github/workflows/" + url.PathEscape(path.Base(file)) + "?ref=" + revision
	content, err := exec.CommandContext(ctx, "gh", "api", endpoint, "-H", "Accept: application/vnd.github.raw+json").Output()
	if err != nil {
		return workflow, fmt.Errorf("read workflow file: %w", err)
	}
	jobs, err := workflowJobs(content)
	if err != nil {
		return workflow, err
	}
	workflow.Name = first(run.Name, workflow.Name)
	workflow.Jobs = applyOutcomes(jobs, workflow.Jobs)
	workflow.HasGraph = true
	return workflow, nil
}

func validWorkflowPath(file string) bool {
	name, ok := strings.CutPrefix(file, ".github/workflows/")
	return ok && name == path.Base(name) &&
		(strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml"))
}

func commitSHA(value string) bool {
	return len(value) == 40 && strings.IndexFunc(value, func(r rune) bool {
		return !strings.ContainsRune("0123456789abcdefABCDEF", r)
	}) == -1
}

type jobNeeds []string

func (needs *jobNeeds) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		var single string
		if err := node.Decode(&single); err != nil {
			return err
		}
		*needs = []string{single}
		return nil
	}
	return node.Decode((*[]string)(needs))
}

func workflowJobs(content []byte) ([]Job, error) {
	var workflow struct{ Jobs yaml.Node }
	if err := yaml.Unmarshal(content, &workflow); err != nil {
		return nil, fmt.Errorf("parse workflow: %w", err)
	}
	if workflow.Jobs.Kind != yaml.MappingNode || len(workflow.Jobs.Content) == 0 {
		return nil, fmt.Errorf("workflow has no jobs")
	}
	var jobs []Job
	for index := 0; index < len(workflow.Jobs.Content); index += 2 {
		id := workflow.Jobs.Content[index].Value
		var job struct {
			Name  string
			Needs jobNeeds
		}
		if err := workflow.Jobs.Content[index+1].Decode(&job); err != nil {
			return nil, fmt.Errorf("parse job %q: %w", id, err)
		}
		jobs = append(jobs, Job{ID: id, Name: first(job.Name, id), Needs: job.Needs})
	}
	return jobs, nil
}

func applyOutcomes(jobs, checks []Job) []Job {
	var unmatched []Job
	for _, check := range checks {
		index := matchJob(jobs, check.Name)
		if index < 0 {
			unmatched = append(unmatched, check)
			continue
		}
		job := &jobs[index]
		job.Checks = append(job.Checks, check.Checks...)
		if job.State == "" || stateRank(check.State, check.Outcome) > stateRank(job.State, job.Outcome) {
			job.State, job.Outcome = check.State, check.Outcome
		}
	}
	return append(jobs, unmatched...)
}

func matchJob(jobs []Job, checkName string) int {
	matched, best := -1, 0
	for i, job := range jobs {
		for _, label := range []string{job.ID, job.Name} {
			if label != "" && (checkName == label || strings.HasPrefix(checkName, label+" (") || strings.HasPrefix(checkName, label+" / ")) {
				if len(label) > best {
					matched, best = i, len(label)
				} else if len(label) == best && matched != i {
					matched = -1
				}
			}
		}
	}
	return matched
}

func stateRank(state Filter, outcome string) int {
	switch {
	case state == Failing:
		return 4
	case state == Pending:
		return 3
	case state == Passing && !strings.EqualFold(outcome, "skipped"):
		return 2
	default:
		return 1
	}
}

func demoWorkflows(checks []Check) []Workflow {
	jobs := []Job{{ID: "prepare", Name: "prepare", State: Passing}}
	var requirements []string
	for i, check := range checks {
		id := fmt.Sprintf("check-%d", i+1)
		requirements = append(requirements, id)
		jobs = append(jobs, Job{ID: id, Name: check.Name, Needs: []string{"prepare"}, State: check.State, Checks: []Check{check}})
	}
	release := Job{ID: "report", Name: "publish report", Needs: requirements, State: Passing}
	for _, check := range checks {
		if check.State == Pending {
			release.State = Pending
		}
		if check.State == Failing {
			release.Outcome = "skipped"
			release.State = Passing
			break
		}
	}
	jobs = append(jobs, release)
	return []Workflow{{Name: "Continuous integration", Jobs: jobs, HasGraph: true}, {
		Name: "Repository policy", HasGraph: true, Jobs: []Job{
			{ID: "metadata", Name: "label validation", State: Passing},
			{ID: "policy", Name: "review policy", State: Passing, Needs: []string{"metadata"}},
		},
	}}
}
