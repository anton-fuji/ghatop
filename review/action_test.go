package review

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func actionFixture(t *testing.T) (View, string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("RECORD", root)
	t.Setenv("RUN_DATA", `{"id":17,"workflow_id":100,"run_attempt":2,"status":"completed","conclusion":"failure"}`)
	t.Setenv("JOB_DATA", `{"id":27,"run_id":17,"run_attempt":2,"status":"completed","conclusion":"failure"}`)
	t.Setenv("POST_ERROR", "")
	view := runFixture(t, `
[ "$GH_PROMPT_DISABLED" = "1" ] || exit 4
echo "$*" >> "$RECORD/calls"
case "$2" in
  repos/team/project/actions/runs/17) echo "$RUN_DATA";;
  repos/team/project/actions/jobs/27) echo "$JOB_DATA";;
  *)
    [ "$3 $4" = "--method POST" ] || exit 4
    echo "$2" >> "$RECORD/posts"
    if [ "$5 $6" = "--input -" ]; then /bin/cat > "$RECORD/body"; fi
    if [ -n "$POST_ERROR" ]; then echo "token=secret $POST_ERROR" >&2; exit 1; fi
    ;;
esac`)
	return view, root
}

func TestRunAction(t *testing.T) {
	for _, tc := range []struct{ kind, endpoint string }{
		{"rerun", "runs/17/rerun"},
		{"failed", "runs/17/rerun-failed-jobs"},
		{"job", "jobs/27/rerun"},
		{"cancel", "runs/17/cancel"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			view, dir := actionFixture(t)
			req := ActionRequest{Kind: tc.kind, RunID: 17, Attempt: 2, WorkflowID: 100}
			if tc.kind == "cancel" {
				t.Setenv("RUN_DATA", `{"id":17,"workflow_id":100,"run_attempt":2,"status":"in_progress"}`)
			}
			prefix := "api repos/team/project/actions/"
			expected := prefix + "runs/17\n" + prefix + tc.endpoint + " --method POST\n"
			if tc.kind == "job" {
				req.JobID = 27
				expected = prefix + "jobs/27\n" + expected
			}
			if err := RunAction(t.Context(), view, req); err != nil {
				t.Fatal(err)
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil || string(calls) != expected {
				t.Fatalf("requests %q want %q: %v", calls, expected, err)
			}
		})
	}
}

func TestWorkflowDispatchBody(t *testing.T) {
	view, dir := actionFixture(t)
	req := ActionRequest{Kind: "dispatch", WorkflowID: 100, Ref: "release/test", Inputs: map[string]string{"component": "@file", "dry-run": "false", "arg": "詳細\n% \" $HOME"}}
	if err := RunAction(t.Context(), view, req); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(filepath.Join(dir, "calls"))
	if err != nil || string(calls) != "api repos/team/project/actions/workflows/100/dispatches --method POST --input -\n" {
		t.Fatalf("unexpected args or user input in argv: %q %v", calls, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "body"))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Ref    string
		Inputs map[string]string
	}
	if json.Unmarshal(data, &got) != nil || got.Ref != req.Ref || !reflect.DeepEqual(got.Inputs, req.Inputs) {
		t.Fatalf("incorrect dispatch body: %q", data)
	}
}

func TestRunActionChanged(t *testing.T) {
	for _, tc := range []struct{ kind, field, data string }{
		{"rerun", "RUN_DATA", `{"id":17,"run_attempt":3,"status":"completed"}`},
		{"rerun", "RUN_DATA", `{"id":17,"run_attempt":2,"status":"queued"}`},
		{"rerun", "RUN_DATA", `{"id":99,"run_attempt":2,"status":"completed"}`},
		{"cancel", "RUN_DATA", `{"id":17,"run_attempt":2,"status":"completed"}`},
		{"failed", "RUN_DATA", `{"id":17,"run_attempt":2,"status":"completed","conclusion":"success"}`},
		{"job", "JOB_DATA", `{"id":27,"run_id":17,"run_attempt":2,"status":"completed","conclusion":"skipped"}`},
		{"job", "JOB_DATA", `{"id":27,"run_id":16,"run_attempt":2,"status":"completed"}`},
		{"job", "JOB_DATA", `{"id":27,"run_id":17,"run_attempt":1,"status":"completed"}`},
		{"job", "JOB_DATA", `{"id":97,"run_id":17,"run_attempt":2,"status":"completed"}`},
		{"job", "JOB_DATA", `{"id":27,"run_id":17,"run_attempt":2,"status":"in_progress"}`},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			view, dir := actionFixture(t)
			t.Setenv(tc.field, tc.data)
			req := ActionRequest{Kind: tc.kind, RunID: 17, Attempt: 2}
			if tc.kind == "job" {
				req.JobID = 27
			}
			if err := RunAction(t.Context(), view, req); !errors.Is(err, ErrActionChanged) {
				t.Errorf("unexpected error %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, "posts")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("posted despite stale selection")
			}
		})
	}
}

func TestRunActionInvalid(t *testing.T) {
	view, dir := actionFixture(t)
	for _, req := range []ActionRequest{
		{Kind: "dispatch", WorkflowID: 100, Ref: "dev\nmain"},
		{Kind: "dispatch", WorkflowID: 100, Ref: ""},
		{Kind: "dispatch", Ref: "main"},
		{Kind: "unknown", RunID: 17, Attempt: 2},
		{Kind: "rerun", RunID: 17},
		{Kind: "job", RunID: 17, Attempt: 2},
		{Kind: "cancel", RunID: -1, Attempt: 2},
	} {
		if err := RunAction(t.Context(), view, req); !errors.Is(err, ErrActionInvalid) {
			t.Errorf("%#v: %v", req, err)
		}
	}
	if err := RunAction(t.Context(), DefaultView(), ActionRequest{Kind: "rerun", RunID: 17, Attempt: 2}); !errors.Is(err, ErrActionInvalid) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "calls")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid request invoked gh")
	}
}

func TestRunActionPostError(t *testing.T) {
	for _, tc := range []struct {
		diagnostic string
		want       error
	}{
		{"HTTP 401", ErrGitHubLogin},
		{"HTTP 403", ErrGitHubAccess},
		{"HTTP 404", ErrGitHubRepository},
		{"HTTP 409", ErrActionChanged},
		{"HTTP 503", ErrActionUnknown},
		{"dial tcp: network is unreachable", ErrActionUnknown},
		{"timed out", ErrActionUnknown},
		{"HTTP 429", nil},
	} {
		t.Run(tc.diagnostic, func(t *testing.T) {
			view, dir := actionFixture(t)
			t.Setenv("POST_ERROR", tc.diagnostic)
			err := RunAction(t.Context(), view, ActionRequest{Kind: "rerun", RunID: 17, Attempt: 2})
			if err == nil || strings.Contains(err.Error(), "secret") {
				t.Fatalf("missing or unsafe error: %v", err)
			}
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Errorf("got %v, want %v", err, tc.want)
				}
			} else if _, limited := RateLimitReset(err); !limited {
				t.Fatalf("missing rate limit: %v", err)
			}
			posts, readErr := os.ReadFile(filepath.Join(dir, "posts"))
			if readErr != nil || string(posts) != "repos/team/project/actions/runs/17/rerun\n" {
				t.Fatalf("expected one POST, got %q: %v", posts, readErr)
			}
		})
	}
}

func TestRunActionCanceledBeforePost(t *testing.T) {
	view, dir := actionFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := RunAction(ctx, view, ActionRequest{Kind: "dispatch", WorkflowID: 100, Ref: "main"}); !errors.Is(err, context.Canceled) || errors.Is(err, ErrActionUnknown) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "posts")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("posted after cancellation")
	}
}
