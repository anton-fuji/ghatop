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
		return demoConversation(pr), nil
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
