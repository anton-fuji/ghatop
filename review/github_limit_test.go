package review

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRateLimitSignals(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	for _, tc := range []struct {
		message        string
		wait           time.Duration
		limited, probe bool
	}{
		{"GraphQL: API rate limit exceeded for user ID 12.", 0, true, true},
		{"RATE_LIMITED", 0, true, true},
		{"gh: Too Many Requests (HTTP 429)", 0, true, false},
		{"HTTP 403: Forbidden", 0, false, false},
		{"HTTP 403: Forbidden\nRetry-After: 43", 43 * time.Second, true, false},
		{"HTTP 403: Resource not accessible by integration\nX-RateLimit-Remaining: 24\nX-RateLimit-Reset: 1700000070", 0, false, false},
		{"HTTP 403\nX-RateLimit-Remaining: 0\nX-RateLimit-Reset: 1700000070", 70 * time.Second, true, false},
		{"gh: You have exceeded a secondary rate limit (HTTP 403)\nX-RateLimit-Reset: 1700000070", 0, true, false},
		{"HTTP/2 429\nReTry-AftER: 12\nX-RateLimit-Reset: 1700000070", 12 * time.Second, true, false},
		{"HTTP 429\nRetry-After: " + now.Add(35*time.Second).Format(time.RFC1123), 35 * time.Second, true, false},
		{"HTTP 429\nRetry-After:  \n", 0, true, false},
		{"HTTP 429\nRetry-After: -1", 0, true, false},
		{"HTTP 429\nRetry-After: 9999999999999999999999", 0, true, false},
		{"HTTP 503", 0, false, false},
		{"read error at line 429", 0, false, false},
	} {
		got, limited, probe := parseLimit(tc.message, now)
		var want time.Time
		if tc.wait > 0 {
			want = now.Add(tc.wait)
		}
		if !got.Equal(want) || limited != tc.limited || probe != tc.probe {
			t.Errorf("%q: %v limited=%t probe=%t", tc.message, got, limited, probe)
		}
	}
	if _, ok := RateLimitReset(nil); ok {
		t.Fatal("nil error marked as limited")
	}
	if _, ok := RateLimitReset(errors.New("gh: HTTP 429")); !ok {
		t.Fatal("custom source throttle lost")
	}
}

func TestRateLimitLookupOnlyForPrimaryFailures(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CALLS", filepath.Join(dir, "requests"))
	now := time.Now().Unix()
	t.Setenv("LIMITS", fmt.Sprintf(`{"resources":{"graphql":{"remaining":0,"reset":%d},"core":{"remaining":0,"reset":%d}}}`, now+600, now+300))
	fakeGitHubCLI(t, `
if [ "$1 $2" = "api rate_limit" ]; then
 echo probe >> "$CALLS"
 echo "$LIMITS"
 exit 0
fi
case "$MODE" in
 graphql) echo '{"errors":[{"type":"RATE_LIMITED","message":"sensitive"}]}'; exit 0 ;;
 primary) echo 'gh: API rate limit exceeded for sensitive' >&2 ;;
 secondary) echo 'gh: You have exceeded a secondary rate limit. sensitive' >&2 ;;
 explicit) echo 'HTTP 429' >&2; echo 'Retry-After: 120' >&2 ;;
 forbidden) echo 'HTTP 403 Forbidden' >&2 ;;
 success) echo '[{"number":1,"title":"Rate limit exceeded"}]'; exit 0 ;;
esac
exit 1`)
	ctx := t.Context()
	v := View{Repo: "team/project", Source: "github", Scope: "all"}
	pr := PR{Number: 2}
	list := func() error { _, err := fetchGitHub(ctx, v); return err }
	for _, tc := range []struct {
		mode    string
		read    func() error
		secs    int64
		limited bool
	}{
		{"success", list, 0, false},
		{"forbidden", list, 0, false},
		{"secondary", list, 0, true},
		{"explicit", list, 120, true},
		{"graphql", list, 600, true},
		{"primary", func() error { _, err := ReadConversation(ctx, v, pr); return err }, 600, true},
		{"primary", func() error { _, err := ReadFiles(ctx, v, pr); return err }, 300, true},
		{"primary", func() error { _, err := LoadWorkflow(ctx, v.Repo, Workflow{RunID: 7}); return err }, 300, true},
		{"primary", func() error { _, err := ReadJobLog(ctx, v, Check{JobID: 9, RunID: 7}); return err }, 300, true},
		{"primary", func() error { _, err := LoadReplay(ctx, v, Workflow{RunID: 7}); return err }, 300, true},
	} {
		t.Setenv("MODE", tc.mode)
		err := tc.read()
		if err != nil && strings.Contains(err.Error(), "sensitive") {
			t.Errorf("leaked diagnostic %v", err)
		}
		if tc.mode == "success" && err != nil {
			t.Fatal(err)
		}
		reset, limited := RateLimitReset(err)
		if limited != tc.limited || tc.secs == 0 && !reset.IsZero() || tc.secs > 0 && (reset.Unix() < now+tc.secs || reset.Unix() > time.Now().Unix()+tc.secs) {
			t.Errorf("mode %q: %v reset %v limited %v", tc.mode, err, reset, limited)
		}
	}
	data, err := os.ReadFile(os.Getenv("CALLS"))
	if err != nil || strings.Count(string(data), "probe") != 6 {
		t.Fatalf("unexpected probes %q %v", data, err)
	}
}
