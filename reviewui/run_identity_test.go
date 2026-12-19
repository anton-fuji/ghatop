package reviewui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/actionsview"
	"github.com/anton-fuji/ghatop/review"
)

func TestRunIdentityColumns(t *testing.T) {
	start := time.Now().Add(-2 * time.Minute)
	for _, locale := range []string{"ja", "en"} {
		a := demoDashboard(t, locale, 120, 20)
		a.runs.open = true
		a.runs.Apply(actionsview.Result{Runs: []review.RepositoryRun{
			{ID: 12345678901, Number: 182, Name: "CI", Title: "Fix: handle empty response", HeadSHA: "a34f812bc", Branch: "main", Event: "push", Status: "completed", Conclusion: "failure", Started: start, Updated: start.Add(64 * time.Second)},
			{ID: 12345678902, Number: 181, Name: "CI", Title: "日本語を追加", HeadSHA: "32bc71eaa", Branch: "main", Event: "push", Status: "completed", Conclusion: "success", Started: start, Updated: start.Add(63 * time.Second)},
		}})
		for _, width := range []int{120, 84, 32} {
			a.width = width
			frame := dashboardText(t, a)
			for i, tc := range []struct{ number, subject, sha, duration string }{
				{"#182", "Fix: handle empty response", "a34f812", "1m 4s"},
				{"#181", "日本語を追加", "32bc71e", "1m 3s"},
			} {
				_, line, _ := strings.Cut(frame, fmt.Sprintf("\x1b[%d;1H", 3+i))
				line, _, _ = strings.Cut(line, "\x1b[")

				for _, want := range []string{"CI", tc.number, tc.duration} {
					if !strings.Contains(line, want) {
						t.Fatalf("width %d missing %q: %q", width, want, line)
					}
				}
				if !strings.Contains(line, string([]rune(tc.subject)[:3])) {
					t.Fatal("title lost", line)
				}
				if width >= 84 && !strings.Contains(line, "main") {
					t.Fatal("branch lost", line)
				}
				if width == 120 && (!strings.Contains(line, tc.subject) || !strings.Contains(line, tc.sha) || !strings.Contains(line, "push")) {
					t.Fatal("missing identity", line)
				}
			}
		}
	}
}
