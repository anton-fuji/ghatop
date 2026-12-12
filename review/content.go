package review

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"
)

type ConversationEntry struct {
	Author, Body, Review string
	Time                 time.Time
}

type Conversation struct {
	Description string
	Entries     []ConversationEntry
}

type ChangedFile struct {
	Filename, Status, Patch string
	PreviousFilename        string `json:"previous_filename"`
	Additions, Deletions    int
}

func ReadConversation(ctx context.Context, view View, pr PR) (Conversation, error) {
	if view.Source == "demo" {
		return Conversation{
			Description: "- Keep the review focused on the changed behavior.\n- Run the CI jobs before merging.",
			Entries: []ConversationEntry{
				{Author: "aoi", Body: "I checked the narrow layout and updated the test fixture.", Time: pr.UpdatedAt},
				{Author: "ren", Body: "Can we cover a long title in the next pass?", Review: "COMMENTED", Time: pr.UpdatedAt.Add(time.Minute)},
			},
		}, nil
	}
	if err := validateContentSource(view, pr.Number); err != nil {
		return Conversation{}, err
	}
	data, err := runGitHubRead(ctx, "pr", "view", fmt.Sprint(pr.Number), "--repo", view.Repo, "--json", "body,comments,reviews")
	if err != nil {
		return Conversation{}, err
	}
	type entry struct {
		Author                 struct{ Login string }
		Body, State            string
		CreatedAt, SubmittedAt time.Time
	}
	var response struct {
		Body              string
		Comments, Reviews []entry
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return Conversation{}, err
	}
	conversation := Conversation{Description: response.Body}
	for _, comment := range response.Comments {
		conversation.Entries = append(conversation.Entries, ConversationEntry{
			Author: comment.Author.Login, Body: comment.Body, Time: comment.CreatedAt,
		})
	}
	for _, review := range response.Reviews {
		if review.SubmittedAt.IsZero() || review.State == "PENDING" {
			continue
		}
		conversation.Entries = append(conversation.Entries, ConversationEntry{
			Author: review.Author.Login, Body: review.Body, Review: review.State, Time: review.SubmittedAt,
		})
	}
	slices.SortStableFunc(conversation.Entries, func(a, b ConversationEntry) int { return a.Time.Compare(b.Time) })
	return conversation, nil
}

func ReadFiles(ctx context.Context, view View, pr PR) ([]ChangedFile, error) {
	if view.Source == "demo" {
		return demoFiles(pr.Number), nil
	}
	if err := validateContentSource(view, pr.Number); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("repos/%s/pulls/%d/files?per_page=100", view.Repo, pr.Number)
	data, err := runGitHubRead(ctx, "api", endpoint)
	if err != nil {
		return nil, err
	}
	var files []ChangedFile
	if err := json.Unmarshal(data, &files); err != nil {
		return nil, err
	}
	return files, nil
}

func validateContentSource(view View, number int) error {
	if view.Source != "github" || number < 1 {
		return fmt.Errorf("PR content is unavailable")
	}
	owner, repo, found := strings.Cut(view.Repo, "/")
	if !found || !validName(owner) || !validName(repo) {
		return fmt.Errorf("invalid GitHub repository")
	}
	return nil
}

func runGitHubRead(ctx context.Context, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, "gh", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("read GitHub PR: %w", err)
	}
	return out, nil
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
