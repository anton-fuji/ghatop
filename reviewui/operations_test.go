package reviewui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/review"
)

func TestOperationRequiresExplicitConfirmation(t *testing.T) {
	a := linkApp(t)
	a.width, a.height = 32, 12
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	posts := filepath.Join(dir, "posts")
	t.Setenv("POSTS", posts)
	script := `#!/bin/sh
case "$2" in
 */runs/101) echo '{"id":101,"workflow_id":5,"run_attempt":1,"status":"completed","conclusion":"failure"}';;
 */runs/101/rerun-failed-jobs) echo "$*" >> "$POSTS";;
 */runs\?*) echo '{"workflow_runs":[]}';;
 *) exit 1;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	a.runs.open = true
	a.acceptRuns(actionsview.Result{Runs: []review.RepositoryRun{{ID: 101, WorkflowID: 5, Attempt: 1, Name: "CI", Status: "completed", Conclusion: "failure"}}})
	press := func(keys string) {
		for _, k := range keys {
			a.handleKey(t.Context(), k, nil, nil)
		}
	}
	press("a\ry\r ")
	if a.runs.op.stage != opConfirm || a.runs.op.pending != nil {
		t.Fatal("implicit submission")
	}
	press("\x1ba\rYY")
	if a.runs.op.pending == nil {
		t.Fatal("missing request")
	}
	err := <-a.runs.op.pending
	if err != nil {
		t.Fatal(err)
	}
	a.finishOperation(t.Context(), err)
	if a.runs.pending == nil {
		t.Fatal("missing refresh")
	}
	a.acceptRuns(<-a.runs.pending)
	data, err := os.ReadFile(posts)
	if err != nil || strings.Count(string(data), "--method POST") != 1 {
		t.Fatalf("requests %s: %v", data, err)
	}
}

func TestWorkflowInputs(t *testing.T) {
	for _, bad := range []string{`null`, `[]`, `{"a":null}`, `{"a":1}`, `{"a":{} }`, `{"a":"b","a":"c"}`, `{"a":"b"}{}`} {
		if _, ok := workflowInputs(bad); ok {
			t.Errorf("accepted %s", bad)
		}
	}
	if v, ok := workflowInputs(`{"env":"staging"}`); !ok || v["env"] != "staging" {
		t.Fatal(v)
	}
	a := linkApp(t)
	a.runs.op = operation{stage: opRef}
	for _, k := range strings.Repeat("a", 4097) + "\r" {
		a.operationKey(t.Context(), k)
	}
	if a.runs.op.stage != opRef || !a.runs.op.overflow {
		t.Fatal("truncated ref accepted")
	}
}
