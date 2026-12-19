package reviewui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

type operationStage uint8

const (
	opClosed operationStage = iota
	opChoose
	opRef
	opInputs
	opConfirm
	opSending
	opResult
)

type operation struct {
	stage      operationStage
	choices    []string
	index, top int
	target     string
	request    review.ActionRequest
	input      []rune
	cursor     int
	overflow   bool
	notice     string
	pending    <-chan error
}

var operationLabels = map[string]message{
	"rerun":    {"全ジョブを再実行", "Re-run all jobs"},
	"failed":   {"失敗ジョブを再実行", "Re-run failed jobs"},
	"cancel":   {"実行をキャンセル", "Cancel run"},
	"job":      {"ジョブを再実行", "Re-run job"},
	"dispatch": {"手動実行", "Run workflow"},
}

func (a *app) beginOperation() {
	s := &a.runs
	row, ok := s.Selected()
	if !ok || s.pending != nil || s.Err != nil || a.View.Source != "github" || a.Sources["github"] != nil || a.poll.limited(time.Now()) {
		return
	}
	run := row
	if parent := s.Parent(); parent != nil {
		run = *parent
	}
	o := operation{stage: opChoose, target: row.Name, request: review.ActionRequest{RunID: run.ID, WorkflowID: run.WorkflowID, Attempt: run.Attempt}}
	if s.Parent() != nil {
		o.request.JobID = row.ID
		if run.Status == "completed" && row.Status == "completed" && row.Conclusion != "skipped" && run.Attempt > 0 {
			o.choices = []string{"job"}
		}
	} else {
		if run.Attempt > 0 {
			switch run.Status {
			case "completed":
				if run.Conclusion == "failure" || run.Conclusion == "timed_out" {
					o.choices = append(o.choices, "failed")
				}
				o.choices = append(o.choices, "rerun")
			case "queued", "waiting", "requested", "in_progress", "pending":
				o.choices = append(o.choices, "cancel")
			}
		}
		if run.WorkflowID > 0 {
			o.choices = append(o.choices, "dispatch")
		}
	}
	if len(o.choices) == 0 {
		o.stage = opResult
		o.notice = a.tr("この状態では操作できません", "No action available in this state")
	}
	s.op = o
}

// Reject duplicate names and nulls, which unmarshalling into a string map silently accepts.
func workflowInputs(value string) (map[string]string, bool) {
	if value == "" {
		return nil, true
	}
	if !json.Valid([]byte(value)) {
		return nil, false
	}
	dec := json.NewDecoder(strings.NewReader(value))
	if tok, _ := dec.Token(); tok != json.Delim('{') {
		return nil, false
	}
	inputs := make(map[string]string)
	for dec.More() {
		key, _ := dec.Token()
		name, ok := key.(string)
		if !ok || strings.TrimSpace(name) == "" || len(inputs) >= 25 {
			return nil, false
		}
		if _, exists := inputs[name]; exists {
			return nil, false
		}
		token, _ := dec.Token()
		v, ok := token.(string)
		if !ok {
			return nil, false
		}
		inputs[name] = v
	}
	return inputs, true
}

func (a *app) operationKey(ctx context.Context, key rune) {
	o := &a.runs.op
	if o.stage == opSending {
		return
	}
	if key == 27 || o.stage == opResult {
		if key == 27 || key == '\r' || key == '\n' || key == 'q' {
			*o = operation{}
		}
		return
	}
	switch o.stage {
	case opChoose:
		switch key {
		case 'j', term.Down:
			o.index = (o.index + 1) % len(o.choices)
		case 'k', term.Up:
			o.index = (o.index + len(o.choices) - 1) % len(o.choices)
		case 'q':
			*o = operation{}
		case '\r', '\n':
			o.request.Kind = o.choices[o.index]
			o.stage = opConfirm
			if o.request.Kind == "dispatch" {
				o.stage = opRef
			}
		}
	case opRef, opInputs:
		if o.overflow && key != 21 {
			return
		}
		o.notice = ""
		switch key {
		case 21:
			if o.overflow {
				o.overflow = false
				o.input = nil
				o.cursor = 0
			} else {
				editLine(&o.input, &o.cursor, key, term.MaxPasteRunes)
			}
		case '\r', '\n':
			value := strings.TrimSpace(string(o.input))
			if o.stage == opRef {
				if value == "" {
					o.notice = a.tr("ブランチかタグを入力", "Enter branch or tag")
					return
				}
				o.request.Ref = value
				o.stage = opInputs
			} else {
				inputs, ok := workflowInputs(value)
				if !ok {
					o.notice = a.tr("文字列のJSONオブジェクトを入力", "Use a JSON object of strings")
					return
				}
				o.request.Inputs = inputs
				o.stage = opConfirm
			}
			o.input = nil
			o.cursor = 0
		default:
			if unicode.IsPrint(key) && len(o.input) >= term.MaxPasteRunes {
				o.overflow = true
				o.notice = a.tr("4096文字まで · Ctrl+U", "4096 max · Ctrl+U")
				return
			}
			editLine(&o.input, &o.cursor, key, term.MaxPasteRunes)
		}
	case opConfirm:
		switch key {
		case 'n', 'N', 'q':
			*o = operation{}
		case 'Y':
			if a.poll.limited(time.Now()) || a.width < 22 || a.height < 9 {
				return
			}
			req, view := o.request, a.View
			ch := make(chan error, 1)
			o.stage, o.pending = opSending, ch
			go func() {
				timeout, cancel := context.WithTimeout(ctx, 30*time.Second)
				defer cancel()
				ch <- review.RunAction(timeout, view, req)
			}()
		default:
			o.top = max(0, o.top+scrollOffset(key, max(1, a.height-6)))
		}
	}
}

func (a *app) finishOperation(ctx context.Context, err error) {
	o := &a.runs.op
	o.stage, o.pending = opResult, nil
	switch {
	case err == nil:
		o.notice = a.tr("GitHub がリクエストを受け付けました", "Request accepted by GitHub")
	case errors.Is(err, review.ErrActionChanged):
		o.notice = a.tr("対象が変わったため中止しました", "Target changed. Nothing sent.")
	case errors.Is(err, review.ErrActionUnknown):
		o.notice = a.tr("結果不明。再操作の前に GitHub を確認してください", "Outcome unknown. Check GitHub before repeating.")
	case errors.Is(err, review.ErrActionInvalid):
		o.notice = a.tr("操作の対象または入力が不正です", "Invalid target or inputs")
	case a.poll.throttle(time.Now(), err):
		o.notice = a.tr("API 利用制限中", "API rate limit reached")
	case errors.Is(err, review.ErrGitHubLogin):
		o.notice = "gh auth login"
	case errors.Is(err, review.ErrGitHubAccess):
		o.notice = a.tr("Actions の書き込み権限を確認", "Check Actions write access")
	default:
		o.notice = a.tr("操作失敗。権限・実行状態・入力を確認", "Action failed. Check permissions, state and inputs.")
	}
	if err == nil || errors.Is(err, review.ErrActionChanged) {
		a.refreshRuns(ctx)
	}
}

func (a *app) drawOperation(c *screen.Canvas) {
	o := &a.runs.op
	w, h := c.Size()
	width, height := min(74, w-2), min(15, h-3)
	x, y := a.popupPosition(c, width, height)
	room, page := width-4, height-3
	title := a.tr("Actions 操作", "Manage Actions")
	hint := "jk  Enter  Esc"
	lines := []string{}
	switch o.stage {
	case opChoose:
		for i, choice := range o.choices {
			prefix := "  "
			if i == o.index {
				prefix = "› "
			}
			lines = append(lines, prefix+a.label(operationLabels[choice]))
		}
	case opRef, opInputs:
		title = a.tr("ブランチ / タグ", "Branch / tag")
		example := "main"
		if o.stage == opInputs {
			title = "Inputs · JSON"
			example = `{"env":"test"}`
			hint = a.tr("Enter 省略  Esc", "Enter Skip  Esc")
		} else {
			hint = "Enter  Esc"
		}
		if len(o.input) > 0 {
			hint = "Enter  Ctrl+U  Esc"
		}
		lines = []string{example, "> " + lineDisplay(o.input, o.cursor, room-2, "▏"), o.notice}
	case opConfirm:
		title = a.tr("操作の確認", "Confirm")
		r := o.request
		lines = []string{a.label(operationLabels[r.Kind]), a.View.Repo}
		if r.Kind == "dispatch" {
			lines = append(lines, fmt.Sprintf("Workflow #%d", r.WorkflowID), "Ref "+r.Ref)
			if len(r.Inputs) > 0 {
				data, _ := json.Marshal(r.Inputs)
				lines = append(lines, string(data))
			}
		} else {
			lines = append(lines, fmt.Sprintf("Run ID %d · %d", r.RunID, r.Attempt))
			if r.JobID > 0 {
				lines = append(lines, fmt.Sprintf("Job #%d", r.JobID))
			}
			if r.Kind == "job" || r.Kind == "failed" {
				lines = append(lines, a.tr("後続の依存ジョブも再実行", "Includes dependent jobs"))
			}
		}
		lines = append(lines, o.target)
		hint = a.tr("Y 実行  Esc 中止", "Y Confirm  Esc")
	case opSending:
		title = "GitHub"
		lines = []string{a.tr("送信中…", "Sending…")}
		hint = ""
	case opResult:
		title = "GitHub"
		lines = []string{o.notice}
		hint = a.tr("Esc 閉じる", "Esc Close")
	}
	var rows []string
	for _, line := range lines {
		if o.stage == opChoose || o.stage == opRef || o.stage == opInputs {
			rows = append(rows, line)
		} else {
			rows = append(rows, screen.WrapText(line, room)...)
		}
	}
	o.top = min(o.top, max(0, len(rows)-page))
	drawPopupFrame(c, x, y, width, height, title, scrollIndicator(o.top, len(rows), page))
	for i, line := range rows[o.top:min(len(rows), o.top+page)] {
		fg := ink
		if o.stage == opChoose && i == o.index {
			fg = link
		}
		if o.stage == opConfirm && i+o.top == 0 || o.stage == opInputs && i == 2 {
			fg = yellow
		}
		c.Text(x+2, y+1+i, room, line, style(fg, popupBG, fg != ink))
	}
	c.Text(x+2, y+height-2, room, hint, style(link, popupBG, true))
}
