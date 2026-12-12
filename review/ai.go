package review

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type proposal struct {
	Filter  *Filter  `json:"filter"`
	Details *[]Field `json:"details"`
}

// Edit returns a complete layout proposal. Data sources and locale stay under app control.
func Edit(ctx context.Context, backend, request string, view View, target string) (View, error) {
	var change proposal
	var err error
	if backend == "codex" {
		change, err = codexEdit(ctx, request, view, target)
	} else {
		change = localEdit(request, view)
	}
	if err != nil {
		return View{}, err
	}
	if change.Filter == nil || change.Details == nil {
		return View{}, errors.New("proposal is missing filter or details")
	}
	view.Filter, view.Details = *change.Filter, *change.Details
	return view, view.Validate()
}

const schema = `{
  "type": "object",
  "additionalProperties": false,
  "required": ["filter", "details"],
  "properties": {
    "filter": {"type": "string", "enum": ["all", "failing", "passing", "pending"]},
    "details": {
      "type": "array",
      "items": {"type": "string", "enum": ["ci", "author", "reviewers", "branches", "url"]}
    }
  }
}`

func codexEdit(ctx context.Context, request string, view View, target string) (proposal, error) {
	temp, err := os.MkdirTemp("", "ghatop-codex-")
	if err != nil {
		return proposal{}, err
	}
	defer os.RemoveAll(temp)
	schemaPath := filepath.Join(temp, "schema.json")
	resultPath := filepath.Join(temp, "proposal.json")
	if err := os.WriteFile(schemaPath, []byte(schema), 0600); err != nil {
		return proposal{}, err
	}
	input, err := json.Marshal(struct {
		Request string  `json:"request"`
		Target  string  `json:"target"`
		Filter  Filter  `json:"filter"`
		Details []Field `json:"details"`
	}{request, target, view.Filter, view.Details})
	if err != nil {
		return proposal{}, err
	}
	cmd := exec.CommandContext(ctx, "codex", "exec", "--ephemeral", "--ignore-user-config", "--sandbox", "read-only",
		"--skip-git-repo-check", "--color", "never", "--output-schema", schemaPath, "-o", resultPath, "-")
	cmd.Dir = temp
	cmd.Stdin = strings.NewReader("Propose a layout for a terminal PR review screen from the JSON below. " +
		"Use the output schema, preserve settings the user did not ask to change, keep detail fields unique and in order. " +
		"Interpret 担当者 as reviewers unless the user specifically requests the author. Use no tools.\n" + string(input))
	if err := cmd.Run(); err != nil {
		return proposal{}, fmt.Errorf("Codex: %w", err)
	}
	data, err := os.ReadFile(resultPath)
	if err != nil {
		return proposal{}, err
	}
	var change proposal
	err = decode(bytes.NewReader(data), &change)
	return change, err
}

func localEdit(request string, view View) proposal {
	request = strings.ToLower(request)
	details := append([]Field{}, view.Details...)
	filter := view.Filter
	remove := containsAny(request, "remove", "hide", "消", "非表示", "外し")
	for _, entry := range []struct {
		field Field
		names []string
	}{
		{CI, []string{"ci", "checks", "ジョブ"}},
		{Author, []string{"author", "作成者"}},
		{Reviewers, []string{"reviewer", "担当者", "レビュアー"}},
		{Branches, []string{"branch", "ブランチ"}},
		{URL, []string{"url", "link", "リンク"}},
	} {
		if !containsAny(request, entry.names...) {
			continue
		}
		index := slices.Index(details, entry.field)
		if remove && index >= 0 {
			details = slices.Delete(details, index, index+1)
		} else if !remove && index < 0 {
			details = append(details, entry.field)
		}
	}
	switch {
	case containsAny(request, "all prs", "show all", "すべて", "全部"):
		filter = All
	case containsAny(request, "failing only", "only fail", "failed only", "失敗だけ", "失敗のみ"):
		filter = Failing
	case containsAny(request, "passing only", "only pass", "成功だけ", "成功のみ"):
		filter = Passing
	case containsAny(request, "pending only", "only pending", "実行中だけ", "未確定のみ"):
		filter = Pending
	}
	return proposal{Filter: &filter, Details: &details}
}

func containsAny(text string, keywords ...string) bool {
	for _, word := range keywords {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}
