package review

import (
	"context"
	"strings"
	"testing"
)

func TestDemoDiffMatchesOverview(t *testing.T) {
	used := make(map[string]bool)
	for _, pr := range demoPRs("ja") {
		files, err := ReadFiles(context.Background(), DefaultView(), pr)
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
		view := DefaultView()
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
