package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

func TestMouseFlags(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	path := filepath.Join(dir, "view.json")
	if err := review.Save(path, review.DefaultView()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want *bool
	}{
		{[]string{"demo"}, nil},
		{[]string{"demo", "--mouse=false"}, new(false)},
		{[]string{"demo", "--mouse=true"}, new(true)},
		{[]string{"github", "--repo", "owner/project", "--mouse=false"}, new(false)},
		{[]string{"open", path, "--mouse"}, new(true)},
		{[]string{"--mouse=false"}, new(false)},
	} {
		opts, err := parseArgs(tc.args)
		if err != nil {
			t.Fatalf("parseArgs(%q): %v", tc.args, err)
		}
		if (opts.Mouse == nil) != (tc.want == nil) || tc.want != nil && *opts.Mouse != *tc.want {
			t.Fatalf("unexpected mouse configuration for %v", tc.args)
		}
	}
	if _, err := parseArgs([]string{"demo", "--mouse=typo"}); err == nil {
		t.Fatal("accepted invalid flag")
	}
}
