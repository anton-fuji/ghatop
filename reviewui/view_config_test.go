package reviewui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestApplyViewConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	view := review.DefaultView()
	view.Source, view.Repo, view.Scope, view.Filter = "github", "owner/repo", "all", review.All
	view.Locale = "en"
	if err := ApplyViewConfig(path, &view); err != nil || view.Locale != "en" || !slices.Equal(view.Details, review.DefaultView().Details) {
		t.Fatalf("missing file changed startup defaults: %+v, %v", view, err)
	}
	for _, tc := range []struct {
		text, wantLang string
		wantDetails    []review.Field
	}{
		{"mouse: false\ntheme: {base: dark}\nlang: ja\ndetails: [author, ci, reviewers, branches, url]\n", "ja", []review.Field{review.Author, review.CI, review.Reviewers, review.Branches, review.URL}},
		{"lang: en\n", "en", review.DefaultView().Details},
		{"details: []\n", "en", []review.Field{}},
		{"details: [url]\ntheme: {colors: {invalid: [red]}}\n", "en", []review.Field{review.URL}},
	} {
		if err := os.WriteFile(path, []byte(tc.text), 0600); err != nil {
			t.Fatal(err)
		}
		got := view
		if err := ApplyViewConfig(path, &got); err != nil {
			t.Fatal(err)
		}
		if got.Locale != tc.wantLang || got.Details == nil || !slices.Equal(got.Details, tc.wantDetails) ||
			got.Repo != view.Repo || got.Scope != view.Scope || got.Source != view.Source || got.Filter != view.Filter {
			t.Errorf("%q: unexpected view %+v", tc.text, got)
		}
	}
}

func TestInvalidViewConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	for _, text := range []string{"lang: zh", "lang: ''", "details: [author, ci, ci]", "details: [other]", "details: ci", "lang: en\ndetails: [CI]", "detail: [ci]"} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		view := review.DefaultView()
		err := ApplyViewConfig(path, &view)
		if err == nil || !strings.Contains(err.Error(), path) || view.Locale != "ja" || !slices.Equal(view.Details, review.DefaultView().Details) {
			t.Errorf("%q: view %+v, err %v", text, view, err)
		}
		if InspectDisplay(path, nil).ConfigValid {
			t.Errorf("doctor accepted %q", text)
		}
	}
}
