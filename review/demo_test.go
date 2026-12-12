package review

import (
	"context"
	"testing"
)

func TestDemoDiffMatchesOverview(t *testing.T) {
	used := make(map[string]bool)
	for _, pr := range demoPRs() {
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
