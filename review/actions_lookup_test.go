package review

import (
	"errors"
	"testing"
)

func TestActionLookupIdentity(t *testing.T) {
	view := runFixture(t, `
 [ "$#" -eq 2 ] || exit 1
 case "$2" in
 repos/team/project/actions/runs/100) echo '{"id":101}' ;;
 repos/team/project/actions/jobs/200) echo '{"id":201,"run_id":100}' ;;
 repos/team/project/actions/jobs/201) echo '{"id":201}' ;;
 *) exit 1 ;;
 esac`)
	if _, err := LoadRepositoryRun(t.Context(), view, 100); !errors.Is(err, ErrActionChanged) {
		t.Fatal(err)
	}
	for _, id := range []int64{200, 201} {
		if _, err := LoadRepositoryJob(t.Context(), view, id); !errors.Is(err, ErrActionChanged) {
			t.Fatal(err)
		}
	}
}
