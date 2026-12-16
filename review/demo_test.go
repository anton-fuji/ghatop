//go:build demo

package review

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDemoDiffMatchesOverview(t *testing.T) {
	used := make(map[string]bool)
	for _, pr := range demoPRs("ja") {
		files, err := ReadFiles(context.Background(), demoView(), pr)
		if err != nil || len(files) == 0 {
			t.Fatalf("PR %d has no diff: %v", pr.Number, err)
		}
		var added, deleted int
		for _, file := range files {
			added += file.Additions
			deleted += file.Deletions
		}
		if len(files) != pr.ChangedFiles || added != pr.Added || deleted != pr.Deleted || used[files[0].Filename] {
			t.Fatalf("PR %d overview and fixture disagree: %+v", pr.Number, files)
		}
		used[files[0].Filename] = true
	}
}

func TestDemoTitleLocale(t *testing.T) {
	source, err := ResolveSource("demo", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"ja", "en"} {
		view := demoView()
		view.Locale = locale
		prs, err := source(t.Context(), view)
		if err != nil {
			t.Fatal(err)
		}
		for _, pr := range prs {
			if locale == "en" && strings.ContainsFunc(pr.Title, func(r rune) bool { return r > 127 }) {
				t.Errorf("unexpected English demo title for #%d: %q", pr.Number, pr.Title)
			}
			if locale == "ja" && pr.Number == 128 && pr.Title != "注文一覧にステータスフィルターを追加" {
				t.Errorf("Japanese title changed: %q", pr.Title)
			}
		}
	}
}

func TestFailureDiffDemo(t *testing.T) {
	t.Setenv("PATH", "")
	for _, lang := range []string{"ja", "en"} {
		pr := demoPRs(lang)[0]
		view := View{Source: "demo", Locale: lang}
		wf := pr.WorkflowRuns()[0]
		check := pr.Checks[0]
		log := demoJobLog(check)
		log.Truncated = true
		got, err := LoadFailureDiff(t.Context(), view, pr, wf, check, log)
		if err != nil || got.BaselineRunID != 7 || got.FailedStep != "✓ 7 → × 8" || !got.Truncated || !slices.Contains(got.Lines, "+     filters_test.go:24: got 3 results, want 2") {
			t.Fatalf("demo diff %+v (%v)", got, err)
		}
		if _, err := LoadFailureDiff(t.Context(), view, pr, wf, pr.Checks[1], log); err == nil || (lang == "ja") != strings.Contains(err.Error(), "失敗") {
			t.Fatalf("non-failing log: %v", err)
		}
	}
}

func TestDemoReplayMatchesWorkflow(t *testing.T) {
	t.Setenv("PATH", "")
	for _, pr := range demoPRs("ja") {
		for _, run := range pr.WorkflowRuns() {
			r, err := LoadReplay(t.Context(), demoView(), run)
			if err != nil || r.Duration <= 0 || len(r.Jobs) != len(run.Jobs) {
				t.Fatalf("demo replay: %+v, %v", r, err)
			}
			ends := map[string]time.Duration{}
			for i, job := range run.Jobs {
				item := r.Jobs[i]
				if item.Name != job.Name || item.State != job.State || item.End > r.Duration {
					t.Fatalf("job mismatch %+v vs %+v", item, job)
				}
				for _, dep := range job.Needs {
					if item.Start < ends[dep] {
						t.Fatalf("%s starts before %s ends", job.ID, dep)
					}
				}
				if item.Outcome == "skipped" && (item.Started || item.Start != item.End) {
					t.Fatalf("skipped job has runtime %+v", item)
				}
				ends[job.ID] = item.End
			}
		}
	}
}

func TestDemoHistory(t *testing.T) {
	t.Setenv("PATH", "")
	for _, pr := range demoPRs("en") {
		for _, workflow := range pr.WorkflowRuns() {
			h, err := LoadHistory(t.Context(), demoView(), pr, workflow)
			if err != nil || len(h.Runs) != 8 {
				t.Fatalf("history: %+v %v", h, err)
			}
			for _, run := range h.Runs {
				if run.Duration <= 0 || len(run.Jobs) != len(workflow.Jobs) {
					t.Fatalf("invalid demo %+v", run)
				}
				for j, job := range run.Jobs {
					if job.State == Pending || job.Name != workflow.Jobs[j].Name {
						t.Fatalf("demo job mismatch %+v", job)
					}
				}
			}
		}
	}
}

func demoView() View {
	v := DefaultView()
	v.Source = "demo"
	return v
}
