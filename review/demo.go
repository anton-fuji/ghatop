package review

import (
	"fmt"
	"strings"
	"time"
)

func demoCheck(name string, state Filter) Check { return Check{Name: name, State: state} }

func demoPRs(locale string) []PR {
	orders, invoices := "注文一覧にステータスフィルターを追加", "請求書のプレビューで日本語の桁揃えを修正"
	if locale == "en" {
		orders, invoices = "Filter orders by status", "Align Japanese invoice text"
	}
	prs := []PR{
		{Number: 128, Title: orders, Author: "aoi", Head: "feat/order-filters", Reviewers: []string{"ren", "platform"}, Checks: []Check{demoCheck("test / integration", Failing), demoCheck("test / unit", Passing), demoCheck("lint / go", Passing)}},
		{Number: 126, Title: "Stream logs without blocking input", Author: "ren", Head: "feat/live-logs", Reviewers: []string{"aoi"}, Checks: []Check{demoCheck("test / race", Failing), demoCheck("build / macOS", Passing), demoCheck("build / Linux", Passing)}},
		{Number: 124, Title: invoices, Author: "mei", Head: "fix/invoice-width", Reviewers: []string{"aoi", "ui"}, Checks: []Check{demoCheck("snapshot / japanese", Failing), demoCheck("test / unit", Passing)}},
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

func demoConversation(pr PR) Conversation {
	return Conversation{
		Description: "- Keep the review focused on the changed behavior.\n- Run the CI jobs before merging.",
		Entries: []ConversationEntry{
			{Author: "aoi", Body: "I checked the narrow layout and updated the test fixture.", Time: pr.UpdatedAt},
			{Author: "ren", Body: "Can we cover a long title in the next pass?", Review: "COMMENTED", Time: pr.UpdatedAt.Add(time.Minute)},
		},
	}
}

func demoFiles(number int) []ChangedFile {
	switch number {
	case 128:
		return []ChangedFile{
			demoFile("internal/review/filters.go", "modified", "@@ -18,3 +18,4 @@ func next(filter Filter) Filter {\n  if filter == Failing {\n-    return Pending\n+    return All\n  }\n+  return Failing"),
			demoFile("internal/review/filters_test.go", "added", "@@ -0,0 +1,3 @@\n+func TestNextIncludesAll(t *testing.T) {\n+    require.Equal(t, All, next(Failing))\n+}"),
		}
	case 126:
		return []ChangedFile{
			demoFile("internal/stream/logs.go", "modified", "@@ -44,2 +44,2 @@ func renderLogs() {\n-    consumeAll(pendingLogs)\n+    consumeAvailable(pendingLogs)\n  }"),
			demoFile("internal/stream/logs_test.go", "added", "@@ -0,0 +1,2 @@\n+func TestInputRemainsResponsive(t *testing.T) {\n+}"),
		}
	case 124:
		return []ChangedFile{
			demoFile("internal/invoice/preview.go", "modified", "@@ -21 +21 @@\n-    return padByRuneCount(value, width)\n+    return padByDisplayWidth(value, width)"),
			demoFile("internal/invoice/testdata/preview-ja.txt", "added", "@@ -0,0 +1 @@\n+注文番号    1234"),
		}
	case 122:
		return []ChangedFile{
			demoFile("docs/keyboard.md", "modified", "@@ -12,2 +12,3 @@ Navigation\n-Use the arrow keys to move.\n+Use the arrow keys or hjkl to move.\n+Press gg to jump to the first row.\n "),
		}
	case 119:
		return []ChangedFile{
			demoFile("internal/stream/viewport/scroll.go", "modified", "@@ -73,2 +73,3 @@ func refresh() {\n-    top = 0\n+    top = min(anchor, maxTop)\n+    remember(top)\n  }"),
			demoFile("internal/stream/viewport/scroll_test.go", "added", "@@ -0,0 +1,2 @@\n+func TestRefreshRetainsScrollAnchor(t *testing.T) {\n+}"),
		}
	}
	return nil
}

func demoFile(name, status, patch string) ChangedFile {
	file := ChangedFile{Filename: name, Status: status, Patch: patch}
	for _, line := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(line, "+"):
			file.Additions++
		case strings.HasPrefix(line, "-"):
			file.Deletions++
		}
	}
	return file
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
