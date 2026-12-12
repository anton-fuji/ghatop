package reviewui

import (
	"slices"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestEditKeepsLiveSelectionAndLanguage(t *testing.T) {
	base := review.DefaultView()
	view := base
	view.Locale = "en"
	view.Filter = review.All
	a := app{
		Options:  Options{View: view},
		prs:      []review.PR{{Number: 126}},
		selected: 126, detailTop: 2, detailFocus: true, editing: true,
	}
	proposal := base
	proposal.Details = append([]review.Field{}, base.Details...)
	proposal.Details = append(proposal.Details, review.Reviewers)
	a.applyEdit(editResult{base: base, next: proposal})
	if a.selected != 126 || a.detailTop != 2 || !a.detailFocus || a.editing {
		t.Fatalf("edit changed live navigation: %+v", a)
	}
	if a.View.Locale != "en" || a.View.Filter != review.All || !slices.Contains(a.View.Details, review.Reviewers) {
		t.Fatalf("edit overwrote current view state: %+v", a.View)
	}
}
