package review

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakePRList(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	contents := `#!/bin/sh
set -eu
[ "$1 $2 $3 $4 $5 $7 $8 $9" = "pr list --repo team/project --limit --state open --json" ] || exit 64
case "${10}" in *isCrossRepository*createdAt*) ;; *) exit 65 ;; esac
` + script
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
