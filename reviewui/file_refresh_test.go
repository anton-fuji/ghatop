package reviewui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestRefreshKeepsDiffFileAcrossReordering(t *testing.T) {
	for _, automatic := range []bool{true, false} {
		a := demoDashboard(t, "en", 120, 28)
		a.View.Source = "github"
		key := pageKey{tab: filesTab, pr: a.selected}
		file := review.ChangedFile{Filename: "c.go", Patch: "@@ -0,0 +1 @@\n" + strings.Repeat("+text\n", 80) + "+needle"}
		a.pages = map[pageKey]pageData{key: {files: []review.ChangedFile{{Filename: "b.go"}, file}}}
		detailPress(t, a, "3]/needle\rz")
		top := a.fileTop
		if top == 0 || a.fileIndex != 1 || a.local.query != "needle" {
			t.Fatal("failed to select a hit near the end of c.go")
		}
		pr, _ := a.selectedPR()
		pr.HeadOID = "updated"
		a.applyRefresh(fetchResult{automatic: automatic, prs: []review.PR{pr}}, pageKey{})
		// A failed fetch and another poll must not overwrite the saved path.
		a.finishPage(key, pageData{err: errors.New("offline")}, time.Now())
		pr.HeadOID = "newer"
		a.applyRefresh(fetchResult{automatic: automatic, prs: []review.PR{pr}}, pageKey{})
		renamed := review.ChangedFile{Filename: "a.go", Status: "renamed", PreviousFilename: file.Filename}
		a.finishPage(key, pageData{files: []review.ChangedFile{renamed, {Filename: "b.go"}, file}}, time.Now())
		a.frame()
		if a.fileIndex != 2 || a.fileTop != top || a.local.query != "needle" || a.zoom.file != 2 || a.fileReplaced {
			t.Fatalf("lost selected file on reorder (automatic=%v)", automatic)
		}
		pr.HeadOID = "renamed"
		a.applyRefresh(fetchResult{automatic: automatic, prs: []review.PR{pr}}, pageKey{})
		a.finishPage(key, pageData{files: []review.ChangedFile{renamed, {Filename: "b.go"}}}, time.Now())
		if a.fileIndex != 0 || a.fileReplaced || a.local.query != "needle" {
			t.Fatal("did not follow a renamed file")
		}
	}
}

func TestRefreshReportsMissingDiffFile(t *testing.T) {
	for _, locale := range []string{"ja", "en"} {
		for _, width := range []int{24, 32, 120} {
			a := demoDashboard(t, locale, width, 12)
			key := pageKey{tab: filesTab, pr: a.selected}
			detailPress(t, a, "3]/return\rz")
			a.fileTop = 15
			pr, _ := a.selectedPR()
			pr.HeadOID = "new"
			a.applyRefresh(fetchResult{automatic: true, prs: []review.PR{pr}}, pageKey{})
			a.finishPage(key, pageData{files: []review.ChangedFile{{Filename: "new.go"}, {Filename: "next.go"}}}, time.Now())
			if a.fileIndex != 0 || a.fileTop != 0 || a.local.query != "" || a.zoom.top != nil {
				t.Fatal("carried file state over to replacement")
			}
			text := dashboardText(t, a)
			if !strings.Contains(text, a.tr("先頭", "first")) || !strings.Contains(text, "new.go") || !strings.Contains(text, a.footerStatus(width)) {
				t.Fatal(text)
			}
			detailPress(t, a, "]")
			if a.fileReplaced || a.fileIndex != 1 {
				t.Fatal("explicit selection did not dismiss notice")
			}
			a.applyRefresh(fetchResult{prs: a.prs}, pageKey{})
			a.finishPage(key, pageData{}, time.Now())
			if a.fileIndex != 0 || !strings.Contains(a.footerStatus(width), a.tr("元のファイルなし", "File unavailable")) {
				t.Fatal("empty diff did not clear selection and report the missing file")
			}
		}
	}
}

func TestRefreshDoesNotCarryFileAcrossPRs(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	detailPress(t, a, "3]")
	a.applyRefresh(fetchResult{prs: a.prs}, pageKey{})
	a.focusList()
	a.moveSelection(1, false)
	a.finishPage(pageKey{tab: filesTab, pr: a.selected}, pageData{files: []review.ChangedFile{{Filename: "new.go"}}}, time.Now())
	if a.fileIndex != 0 || a.fileReplaced {
		t.Fatal("previous PR's file was carried into the new PR")
	}
}

func TestMissingFileNoticeFollowsPreview(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	detailPress(t, a, "3]h")
	key := pageKey{tab: filesTab, pr: a.selected}
	a.applyRefresh(fetchResult{prs: a.prs}, pageKey{})
	a.finishPage(key, pageData{files: []review.ChangedFile{{Filename: "new.go"}}}, time.Now())
	if !strings.Contains(a.footerStatus(a.width), "File missing") {
		t.Fatal("preview changed silently")
	}
	a.width = 32
	if strings.Contains(a.footerStatus(a.width), "File missing") {
		t.Fatal("notice leaked into list without a preview")
	}
	detailPress(t, a, "l")
	if !strings.Contains(a.footerStatus(a.width), "File missing") {
		t.Fatal("missing notice in detail")
	}
}
