package reviewui

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func replayFrameText(t *testing.T, a *app, data review.Replay, width, height int) string {
	t.Helper()
	c := screen.New(width+6, height+4, nil)
	a.drawReplay(c, 3, 2, width, height, data)
	var out strings.Builder
	if err := screen.NewRenderer(&out).Draw(c); err != nil {
		t.Fatal(err)
	}
	return regexp.MustCompile("\x1b\\[[0-9;]*[mH]").ReplaceAllString(out.String(), "")
}

func TestReplayOutcomesAppearAtCompletion(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}}
	a.View.Locale = "en"
	data := review.Replay{Duration: time.Minute, Jobs: []review.ReplayJob{
		{Name: "compile", End: 12 * time.Second, State: review.Passing, Started: true, Finished: true},
		{Name: "test / integration", Start: 12 * time.Second, End: time.Minute, State: review.Failing, Started: true, Finished: true},
		{Name: "release", Start: time.Minute, End: time.Minute, State: review.Passing, Outcome: "skipped", Finished: true},
	}}
	a.replay.position = 12 * time.Second
	a.replay.playing = true
	got := replayFrameText(t, &a, data, 116, 18)
	for _, marker := range []string{"▶ 00:12 / 01:00", "Playing", "1 running", "1 waiting", "1 passed", "✓ compile", "● test / integration", "○ release", "┄", "━"} {
		if !strings.Contains(got, marker) {
			t.Fatalf("missing %q in %q", marker, got)
		}
	}
	if strings.ContainsAny(got, "×−") {
		t.Fatalf("future results at 12s: %q", got)
	}
	track := a.replay.track
	if track.Min.Y != 2 || track.Dy() != 1 || track.Dx() < 20 || track.Min.X < 3 || track.Max.X > 119 {
		t.Fatalf("track %v", track)
	}
	a.replay.position = time.Minute
	got = replayFrameText(t, &a, data, 116, 18)
	for _, marker := range []string{"■ 01:00 / 01:00", "End", "1 failed", "1 skipped", "× test / integration", "− release", "00:48"} {
		if !strings.Contains(got, marker) {
			t.Fatalf("missing %q in %q", marker, got)
		}
	}
	if strings.Contains(got, "┄") || track != a.replay.track {
		t.Fatal("track changed or future bars remain")
	}
}

func TestReplayCompactScrollAndIncompleteResults(t *testing.T) {
	a := app{Options: Options{View: review.DefaultView()}}
	data := review.Replay{Duration: 90 * time.Second, Jobs: []review.ReplayJob{
		{Name: "起動", End: 5 * time.Second, State: review.Passing, Started: true, Finished: true},
		{Name: "test / integration", Start: 5 * time.Second, End: 90 * time.Second, Started: true, State: review.Pending},
		{Name: "配布", State: review.Pending},
	}}
	a.replay.top = 99
	a.replay.position = data.Duration
	got := replayFrameText(t, &a, data, 28, 3)
	for _, marker := range []string{"01:30/01:30", "↑", "● …integration", "○ 配布"} {
		if !strings.Contains(got, marker) {
			t.Fatalf("missing %q in %q", marker, got)
		}
	}
	if a.replay.top != 1 || a.replay.track.Empty() {
		t.Fatal("wrong compact scroll or missing track")
	}
	got = replayFrameText(t, &a, review.Replay{Jobs: []review.ReplayJob{{Name: "linux", State: review.Passing, Finished: true}}}, 28, 3)
	if !a.replay.track.Empty() || !strings.Contains(got, "✓ linux") {
		t.Fatal("instant jobs need outcomes but no scrubber")
	}
}

func TestReplayLongClockAndScale(t *testing.T) {
	if got := replayClock(25*time.Hour + 2*time.Minute + 7*time.Second); got != "25:02:07" {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		at   time.Duration
		want int
	}{{0, 0}, {time.Hour * 12, 50}, {time.Hour * 24, 100}, {time.Hour * 25, 100}} {
		if got := replayColumn(tc.at, 24*time.Hour, 101); got != tc.want {
			t.Fatalf("column for %s: got %d, want %d", tc.at, got, tc.want)
		}
	}
}
