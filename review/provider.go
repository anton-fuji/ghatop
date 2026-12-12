package review

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Check struct {
	Name     string
	State    Filter
	Workflow string
	RunID    int64
	JobID    int64
	URL      string
	Outcome  string
}

type PR struct {
	Number                         int
	Title, Author, Head, Base, URL string
	HeadOID                        string
	Reviewers                      []string
	Checks                         []Check
	Workflows                      []Workflow
	Draft                          bool
	ReviewDecision, MergeState     string
	Labels, Assignees              []string
	ChangedFiles, Added, Deleted   int
	HasDiffStats                   bool
	UpdatedAt                      time.Time
}

func (pr PR) State() Filter {
	if len(pr.Checks) == 0 {
		return Pending
	}
	state := Passing
	for _, check := range pr.Checks {
		if check.State == Failing {
			return Failing
		}
		if check.State == Pending {
			state = Pending
		}
	}
	return state
}

// Source retrieves the current PRs for a view.
type Source func(context.Context, View) ([]PR, error)

// ResolveSource finds a registered source or uses the built-in demo or GitHub implementation.
func ResolveSource(name string, sources map[string]Source) (Source, error) {
	if source := sources[name]; source != nil {
		return source, nil
	}
	switch name {
	case "demo":
		return func(context.Context, View) ([]PR, error) { return demoPRs(), nil }, nil
	case "github":
		return fetchGitHub, nil
	default:
		return nil, fmt.Errorf("unregistered source %q", name)
	}
}

func fetchGitHub(ctx context.Context, view View) ([]PR, error) {
	args := []string{"pr", "list", "--repo", view.Repo, "--limit", "20", "--state", "open",
		"--json", "number,title,author,headRefName,headRefOid,baseRefName,url,reviewRequests,statusCheckRollup,isDraft,reviewDecision,mergeStateStatus,labels,assignees,changedFiles,additions,deletions,updatedAt"}
	if view.Scope == "requested" {
		args = append(args, "--search", "review-requested:@me")
	}
	cmd := exec.CommandContext(ctx, "gh", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if stderr.Len() > 0 {
			return nil, fmt.Errorf("gh: %s", strings.TrimSpace(strings.SplitN(stderr.String(), "\n", 2)[0]))
		}
		return nil, fmt.Errorf("gh: %w", err)
	}
	var records []struct {
		Number                                           int
		Title, HeadRefName, HeadRefOid, BaseRefName, URL string
		Author                                           struct{ Login string }
		ReviewRequests                                   []struct{ Login, Name, Slug string }
		StatusCheckRollup                                []struct{ Name, Context, Status, Conclusion, State, WorkflowName, DetailsURL, TargetURL string }
		IsDraft                                          bool
		ReviewDecision, MergeStateStatus                 string
		Labels                                           []struct{ Name string }
		Assignees                                        []struct{ Login string }
		ChangedFiles, Additions, Deletions               int
		UpdatedAt                                        time.Time
	}
	if err := json.Unmarshal(out, &records); err != nil {
		return nil, fmt.Errorf("decode GitHub PRs: %w", err)
	}
	prs := make([]PR, 0, len(records))
	for _, item := range records {
		pr := PR{Number: item.Number, Title: item.Title, Author: item.Author.Login,
			Head: item.HeadRefName, HeadOID: item.HeadRefOid, Base: item.BaseRefName, URL: item.URL,
			Draft: item.IsDraft, ReviewDecision: item.ReviewDecision, MergeState: item.MergeStateStatus,
			ChangedFiles: item.ChangedFiles, Added: item.Additions, Deleted: item.Deletions, HasDiffStats: true,
			UpdatedAt: item.UpdatedAt}
		for _, label := range item.Labels {
			pr.Labels = append(pr.Labels, label.Name)
		}
		for _, assignee := range item.Assignees {
			pr.Assignees = append(pr.Assignees, assignee.Login)
		}
		for _, reviewer := range item.ReviewRequests {
			if label := first(reviewer.Login, reviewer.Slug, reviewer.Name); label != "" {
				pr.Reviewers = append(pr.Reviewers, label)
			}
		}
		for _, check := range item.StatusCheckRollup {
			name := first(check.Name, check.Context, "CI")
			outcome := first(check.Conclusion, check.State, check.Status)
			checkURL := first(check.DetailsURL, check.TargetURL)
			runID := actionRunID(view.Repo, checkURL)
			pr.Checks = append(pr.Checks, Check{Name: name, State: checkState(outcome), Outcome: outcome,
				Workflow: check.WorkflowName, RunID: runID, JobID: actionsJobID(runID, checkURL), URL: checkURL})
		}
		prs = append(prs, pr)
	}
	return prs, nil
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func checkState(state string) Filter {
	switch strings.ToUpper(state) {
	case "SUCCESS", "NEUTRAL", "SKIPPED":
		return Passing
	case "FAILURE", "ERROR", "TIMED_OUT", "ACTION_REQUIRED", "CANCELLED", "STALE", "STARTUP_FAILURE":
		return Failing
	default:
		return Pending
	}
}

func demoCheck(name string, state Filter) Check { return Check{Name: name, State: state} }

func demoPRs() []PR {
	prs := []PR{
		{Number: 128, Title: "注文一覧にステータスフィルターを追加", Author: "aoi", Head: "feat/order-filters", Reviewers: []string{"ren", "platform"}, Checks: []Check{demoCheck("test / integration", Failing), demoCheck("test / unit", Passing), demoCheck("lint / go", Passing)}},
		{Number: 126, Title: "Stream logs without blocking input", Author: "ren", Head: "feat/live-logs", Reviewers: []string{"aoi"}, Checks: []Check{demoCheck("test / race", Failing), demoCheck("build / macOS", Passing), demoCheck("build / Linux", Passing)}},
		{Number: 124, Title: "請求書のプレビューで日本語の桁揃えを修正", Author: "mei", Head: "fix/invoice-width", Reviewers: []string{"aoi", "ui"}, Checks: []Check{demoCheck("snapshot / japanese", Failing), demoCheck("test / unit", Passing)}},
		{Number: 122, Title: "Document the keyboard shortcuts", Author: "haru", Head: "docs/keyboard", Checks: []Check{demoCheck("docs / links", Passing)}},
		{Number: 119, Title: "Keep scroll position when data refreshes", Author: "sora", Head: "fix/refresh-scroll", Checks: []Check{demoCheck("test / integration", Pending), demoCheck("lint / go", Passing)}},
	}
	for i := range prs {
		prs[i].Base = "main"
		prs[i].ReviewDecision = "REVIEW_REQUIRED"
		prs[i].MergeState = "BLOCKED"
		prs[i].HasDiffStats = true
		files := demoFiles(prs[i].Number)
		prs[i].ChangedFiles = len(files)
		for _, file := range files {
			prs[i].Added += file.Additions
			prs[i].Deleted += file.Deletions
		}
		prs[i].UpdatedAt = time.Date(2026, 12, 12, 1, 24-i, 0, 0, time.UTC)
		prs[i].Labels = []string{"enhancement", "go"}
		prs[i].Assignees = []string{prs[i].Author}
		prs[i].Workflows = demoWorkflows(prs[i].Checks)
		prs[i].URL = fmt.Sprintf("https://example.com/pull/%d", prs[i].Number)
	}
	prs[1].ReviewDecision = "CHANGES_REQUESTED"
	prs[2].Draft, prs[2].MergeState = true, "DRAFT"
	prs[3].ReviewDecision, prs[3].MergeState = "APPROVED", "CLEAN"
	return prs
}
