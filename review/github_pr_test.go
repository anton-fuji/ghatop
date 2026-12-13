package review

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fakePRList(t *testing.T, script string) {
	t.Helper()
	fakeGitHubCLI(t, `
[ "$1 $2 $3 $4 $5 $7 $8 $9" = "pr list --repo team/project --limit --state open --json" ] || exit 64
case "${10}" in *isCrossRepository*createdAt*) ;; *) exit 65 ;; esac
`+script)
}

func fakeGitHubCLI(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	contents := "#!/bin/sh\nset -eu\n" + script
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(contents), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestFetchAllPRsBeyondOnePage(t *testing.T) {
	fakePRList(t, `
[ "$#" = 10 ] && [ "$6" -gt 1000 ] || exit 66
printf '['
i=1
while [ "$i" -le 1000 ]; do
 printf '{"number":%s},' "$i"
 i=$((i+1))
done
printf '%s\n' '{"number":1001,"headRefName":"feature","isCrossRepository":false,"statusCheckRollup":[{"name":"build","conclusion":"FAILURE","detailsUrl":"https://github.com/team/project/actions/runs/7/job/123"}]}]'
`)
	prs, err := fetchGitHub(t.Context(), View{Repo: "team/project", Scope: "all"})
	if err != nil || len(prs) != 1001 {
		t.Fatalf("got %d PRs, %v", len(prs), err)
	}
	last := prs[1000]
	if last.Head != "feature" || last.CrossRepository || last.State() != Failing || last.Checks[0].JobID != 123 || !prs[0].CrossRepository {
		t.Fatalf("missing routing or check metadata: %+v", last)
	}
}

func TestFetchRequestedPRsAcrossSearchWindows(t *testing.T) {
	const script = `
[ "$6" = 1000 ] && [ "${11}" = --search ] || exit 66
case "${12}" in
 "review-requested:@me sort:created-desc") /bin/cat "$FIRST" ;;
 "review-requested:@me sort:created-desc created:<=2026-12-11T10:00:00Z") %s ;;
 *) exit 67 ;;
esac
`
	first := filepath.Join(t.TempDir(), "first.json")
	var data strings.Builder
	data.WriteString("[")
	for number := 1002; number > 3; number-- {
		fmt.Fprintf(&data, `{"number":%d,"createdAt":"2026-12-11T12:00:00Z"},`, number)
	}
	data.WriteString(`{"number":3,"createdAt":"2026-12-11T10:00:00Z"}]`)
	if err := os.WriteFile(first, []byte(data.String()), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FIRST", first)
	for _, tc := range []struct{ name, second, wantErr string }{
		{"same second", `echo '[{"number":3},{"number":2,"createdAt":"2026-12-11T10:00:00Z"},{"number":1}]'`, ""},
		{"failure", `echo "rate limited" >&2; exit 1`, "rate limited"},
		{"invalid", `echo '[{}]'`, "invalid pull request"},
		{"stalled", `/bin/cat "$FIRST"`, "could not advance"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakePRList(t, fmt.Sprintf(script, tc.second))
			prs, err := fetchGitHub(t.Context(), View{Repo: "team/project", Scope: "requested"})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || prs != nil {
					t.Fatalf("expected no partial results and error %q, got %d PRs, %v", tc.wantErr, len(prs), err)
				}
				return
			}
			if err != nil || len(prs) != 1002 {
				t.Fatalf("got %d PRs, %v", len(prs), err)
			}
			for i, pr := range prs {
				if pr.Number != 1002-i {
					t.Fatalf("unexpected PR #%d at %d", pr.Number, i)
				}
			}
		})
	}
}

func TestRefreshGitHubKeepsDetailsAndPollsEveryCheck(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	t.Setenv("CALLS", calls)
	fakePRList(t, `
case "${10}" in
  *reviewRequests*|*labels*|*assignees*|*changedFiles*|*additions*|*deletions*) exit 70 ;;
  *headRefOid*statusCheckRollup*updatedAt*) ;;
  *) exit 71 ;;
esac
echo poll >>"$CALLS"
echo '[{"number":3,"headRefOid":"abc","updatedAt":"2026-12-11T10:00:00Z","isCrossRepository":false,"mergeStateStatus":"BLOCKED","statusCheckRollup":[{"name":"build","conclusion":"FAILURE","detailsUrl":"https://github.com/team/project/actions/runs/9/job/13"}]},{"number":2,"headRefOid":"def","updatedAt":"2026-12-11T10:00:00Z","statusCheckRollup":[]}]'
`)
	stamp := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	previous := []PR{
		{Number: 1, HeadOID: "gone", UpdatedAt: stamp, HasDiffStats: true},
		{Number: 2, HeadOID: "def", UpdatedAt: stamp, HasDiffStats: true, Checks: []Check{{State: Failing}}},
		{Number: 3, HeadOID: "abc", UpdatedAt: stamp, HasDiffStats: true, Added: 12, Deleted: 3, ChangedFiles: 2, Reviewers: []string{"bob"}, Labels: []string{"bug"}, Assignees: []string{"kim"}, Checks: []Check{{State: Passing}}},
	}
	prs, fullNext, err := RefreshGitHub(t.Context(), View{Repo: "team/project", Scope: "all"}, previous)
	if err != nil || fullNext || len(prs) != 2 {
		t.Fatalf("refresh: %+v %v", prs, err)
	}
	got := prs[0]
	if got.Number != 3 || got.State() != Failing || got.Checks[0].JobID != 13 || got.MergeState != "BLOCKED" || got.CrossRepository || prs[1].Number != 2 || prs[1].State() != Pending || !prs[1].CrossRepository {
		t.Fatalf("stale checks or routing: %+v", prs)
	}
	if !got.HasDiffStats || got.Added != 12 || got.Deleted != 3 || got.ChangedFiles != 2 || strings.Join(got.Reviewers, ",") != "bob" || strings.Join(got.Labels, ",") != "bug" || strings.Join(got.Assignees, ",") != "kim" {
		t.Fatalf("lost metadata: %+v", got)
	}
	if previous[2].State() != Passing || previous[1].State() != Failing {
		t.Fatal("refresh mutated the previous snapshot")
	}
	if data, err := os.ReadFile(calls); err != nil || string(data) != "poll\n" {
		t.Fatalf("expected one poll, got %q (%v)", data, err)
	}
}

func TestRefreshGitHubChangedPR(t *testing.T) {
	stamp := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	previous := []PR{
		{Number: 1, HeadOID: "a", UpdatedAt: stamp, HasDiffStats: true, Added: 12},
		{Number: 2, HeadOID: "b", UpdatedAt: stamp, HasDiffStats: true, Added: 7},
	}
	view := View{Repo: "team/project", Scope: "all"}
	for _, tc := range []struct {
		name, response string
		count          int
	}{
		{"new commit", `{"number":1,"state":"OPEN","headRefOid":"c","additions":18,"statusCheckRollup":[{"name":"check","conclusion":"FAILURE"}]}`, 2},
		{"closed during poll", `{"number":1,"state":"MERGED"}`, 1},
		{"wrong number", `{"number":2,"state":"OPEN"}`, 0},
		{"missing state", `{"number":1}`, 0},
		{"invalid", `{bad`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DETAIL", tc.response)
			fakeGitHubCLI(t, `
case "$1 $2" in
  "pr list") echo '[{"number":1,"headRefOid":"a","updatedAt":"2026-12-11T10:00:01Z"},{"number":2,"headRefOid":"b","updatedAt":"2026-12-11T10:00:00Z"}]' ;;
  "pr view")
    [ "$3 $4 $5 $6" = "1 --repo team/project --json" ] || exit 64
    case "$7" in *statusCheckRollup*labels*state*) ;; *) exit 65 ;; esac
    echo "$DETAIL" ;;
  *) exit 66 ;;
esac`)
			prs, fullNext, err := RefreshGitHub(t.Context(), view, previous)
			if len(prs) != tc.count || (err != nil) != (tc.count == 0) || !fullNext {
				t.Fatalf("refresh: %+v fullNext=%t err=%v", prs, fullNext, err)
			}
			if tc.count > 0 && prs[tc.count-1].Added != 7 {
				t.Fatal("lost unchanged PR data")
			}
			if tc.count == 2 && (prs[0].HeadOID != "c" || prs[0].Added != 18 || prs[0].State() != Failing) {
				t.Fatal("point lookup mixed snapshots")
			}
		})
	}
}

func TestRefreshGitHubBatchesChangedPRs(t *testing.T) {
	stamp := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	previous := []PR{{Number: 1, HeadOID: "old", UpdatedAt: stamp, HasDiffStats: true}}
	for _, scope := range []string{"all", "requested"} {
		t.Run(scope, func(t *testing.T) {
			calls := filepath.Join(t.TempDir(), "calls")
			t.Setenv("CALLS", calls)
			t.Setenv("SCOPE", scope)
			fakePRList(t, `
if [ "$SCOPE" = requested ]; then [ "${11}" = --search ] || exit 69; fi
case "${10}" in
  *labels*) echo full >>"$CALLS"; echo '[{"number":1,"additions":9},{"number":2,"additions":21}]' ;;
  *) echo poll >>"$CALLS"; echo '[{"number":1,"headRefOid":"new","updatedAt":"2026-12-11T10:00:00Z"},{"number":2}]' ;;
esac`)
			prs, fullNext, err := RefreshGitHub(t.Context(), View{Repo: "team/project", Scope: scope}, previous)
			if err != nil || !fullNext || len(prs) != 2 || prs[0].Added != 9 || prs[1].Added != 21 {
				t.Fatalf("refresh: %+v fullNext=%t err=%v", prs, fullNext, err)
			}
			if data, err := os.ReadFile(calls); err != nil || string(data) != "poll\nfull\n" {
				t.Fatalf("unexpected calls: %q %v", data, err)
			}
		})
	}
}
