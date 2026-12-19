package reviewui

import (
	"image"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/internal/term"
	"github.com/anton-fuji/ghatop/review"
)

func mouseApp() *app {
	view := review.DefaultView()
	view.Locale = "en"
	view.Source = "github"
	a := &app{Options: Options{View: view}, width: 120, height: 28, selected: 1}
	for i := 1; i <= 4; i++ {
		pr := review.PR{Number: i, Title: "PR", Checks: []review.Check{
			{Name: "test", State: review.Failing, JobID: 1, RunID: 11},
			{Name: "lint", State: review.Failing, JobID: 2, RunID: 11},
			{Name: "pass", State: review.Passing, JobID: 3, RunID: 11},
		}}
		a.prs = append(a.prs, pr)
	}
	a.frame()
	return a
}

func pointer(t *testing.T, a *app, kind term.MouseKind, p image.Point, ms int) {
	t.Helper()
	key := a.mouseKey(term.Mouse{Kind: kind, X: p.X, Y: p.Y}, time.UnixMilli(int64(ms)))
	if key != 0 && a.handleKey(t.Context(), key, nil, nil) {
		t.Fatal("unexpected quit")
	}
	a.frame()
}

func clickAt(t *testing.T, a *app, p image.Point, ms int) {
	pointer(t, a, term.MousePress, p, ms)
	pointer(t, a, term.MouseRelease, p, ms+10)
}

func TestMouseListTabsAndPopup(t *testing.T) {
	a := mouseApp()
	p := image.Pt(6, 8)
	clickAt(t, a, p, 0)
	if a.selected != 2 || a.detailFocus {
		t.Fatal("single click did not select second PR")
	}
	clickAt(t, a, p, 510)
	if a.detailFocus {
		t.Fatal("slow clicks opened details")
	}
	clickAt(t, a, p.Add(image.Pt(1, 0)), 600)
	if !a.detailFocus {
		t.Fatal("double click did not open details")
	}
	clickAt(t, a, image.Pt(54, 4), 900)
	if a.tab != checksTab {
		t.Fatal("checks tab did not open")
	}
	a.helpOpen = true
	a.frame()
	pointer(t, a, term.WheelDown, a.mouse.popup.Min.Add(image.Pt(2, 2)), 1000)
	if a.helpTop != 1 {
		t.Fatal("help scroll")
	}
	clickAt(t, a, image.Pt(5, 4), 1100)
	if a.helpOpen || a.tab != checksTab {
		t.Fatal("popup click fell through to overview tab")
	}
	a.openPrompt(commandPrompt, "ci-s")
	a.frame()
	p = a.mouse.popup.Min.Add(image.Pt(4, 2))
	clickAt(t, a, p, 1200)
	clickAt(t, a, p, 1300)
	if a.prompt != commandPrompt || string(a.input) != "ci-s" {
		t.Fatal("mouse executed or completed command")
	}
	clickAt(t, a, image.Pt(0, 0), 1400)
	if a.prompt != noPrompt {
		t.Fatal("outside click did not dismiss palette")
	}
}

func TestMouseScrollAndResize(t *testing.T) {
	a := mouseApp()
	a.height = 16
	a.frame()
	pointer(t, a, term.WheelDown, image.Pt(80, 8), 0)
	if a.selected != 1 || a.detailTop != 1 || a.detailFocus {
		t.Fatal("right scroll changed list or focus")
	}
	pointer(t, a, term.WheelDown, image.Pt(5, 8), 100)
	if a.selected != 2 || a.detailTop != 0 {
		t.Fatal("left scroll did not change PR")
	}
	p := image.Pt(a.mouse.divider-1, 7)
	pointer(t, a, term.MousePress, p, 200)
	pointer(t, a, term.MouseDrag, image.Pt(70, 7), 220)
	pointer(t, a, term.MouseRelease, image.Pt(70, 7), 230)
	pointer(t, a, term.MouseDrag, image.Pt(45, 7), 240)
	if a.mouse.divider != 71 {
		t.Fatalf("divider %d", a.mouse.divider)
	}
	a.width = 84
	a.frame()
	if a.mouse.divider > 45 {
		t.Fatal("divider not clamped after resize")
	}
	a.width = 32
	a.frame()
	if a.mouse.divider != 0 {
		t.Fatal("narrow layout retained a drag handle")
	}
}

func TestMouseChoosesExactJobAndHandlesRefresh(t *testing.T) {
	a := mouseApp()
	a.openTab(checksTab)
	a.frame()
	p := image.Pt(8, 9)
	clickAt(t, a, p, 0)
	if a.jobLog != nil || a.checkChoice != "1:job:2" {
		t.Fatalf("wrong selection %q", a.checkChoice)
	}
	a.prs[0].Checks[1].JobID = 8
	a.frame()
	clickAt(t, a, p, 100)
	if a.jobLog != nil {
		t.Fatal("double click crossed job identities")
	}
	clickAt(t, a, p, 200)
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 8 {
		t.Fatal("wrong log opened")
	}
	a.handleJobLogKey(27)
	a.frame()
	clickAt(t, a, image.Pt(8, 10), 300)
	clickAt(t, a, image.Pt(8, 10), 400)
	if a.jobLog != nil {
		t.Fatal("passing job opened previous failure")
	}
}

func TestMouseOverviewLogRestoresSplit(t *testing.T) {
	a := mouseApp()
	var p image.Point
	for _, target := range a.mouse.targets {
		if target.failure == "1:job:2" {
			p = target.area.Min
		}
	}
	clickAt(t, a, p, 0)
	clickAt(t, a, p, 100)
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 2 {
		t.Fatal("overview opened wrong log")
	}
	a.handleJobLogKey(27)
	if !a.dashboard() || a.tab != overviewTab || a.checkChoice != "" {
		t.Fatal("lost split view or changed Checks selection")
	}
}

func TestMousePreservesMatrixMember(t *testing.T) {
	a := mouseApp()
	pr := &a.prs[0]
	pr.Workflows = []review.Workflow{{RunID: 11, Jobs: []review.Job{
		{ID: "matrix", Name: "test", State: review.Failing, Checks: pr.Checks[:2]},
	}}}
	a.checkChoice = "1:job:2"
	a.openTab(checksTab)
	a.frame()
	p := image.Pt(9, 8)
	clickAt(t, a, p, 0)
	clickAt(t, a, p, 100)
	if a.jobLog == nil || a.jobLog.target().Check.JobID != 2 {
		t.Fatal("matrix selection reset on double click")
	}
}

func TestMouseDoesNotTypeIntoPrompts(t *testing.T) {
	a := mouseApp()
	for _, mode := range []promptMode{searchPrompt, logSearchPrompt} {
		a.openPrompt(mode, "既存")
		a.frame()
		clickAt(t, a, image.Pt(6, 8), 0)
		pointer(t, a, term.WheelDown, image.Pt(10, 5), 50)
		if a.prompt != mode || a.selected != 1 || string(a.input) != "既存" {
			t.Fatal("mouse changed prompt or background selection")
		}
	}
}

func TestFooterJobClicks(t *testing.T) {
	for _, width := range []int{32, 120} {
		a := mouseApp()
		a.width = width
		a.openTab(checksTab)
		a.frame()
		var left, right image.Rectangle
		for _, target := range a.mouse.targets {
			switch target.key {
			case '{':
				left = target.area
			case '}':
				right = target.area
			}
		}
		if left.Dx() != 1 || right.Dx() != 1 || left.Min.Add(image.Pt(1, 0)) != right.Min {
			t.Fatalf("%d columns: expected adjacent job buttons, got %v %v", width, left, right)
		}
		clickAt(t, a, right.Min, 0)
		if a.checkChoice != "1:job:2" {
			t.Fatalf("next job: %q", a.checkChoice)
		}
		clickAt(t, a, left.Min, 100)
		if a.checkChoice != "1:job:1" {
			t.Fatalf("previous job: %q", a.checkChoice)
		}
	}
}
