package main

import (
	"testing"
)

func TestMouseFlags(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, tc := range []struct {
		args []string
		want *bool
	}{
		{[]string{"--repo", "owner/repo"}, nil},
		{[]string{"--repo", "owner/repo", "--mouse=false"}, new(false)},
		{[]string{"--repo", "owner/repo", "--mouse=true"}, new(true)},
		{[]string{"github", "--repo", "owner/project", "--mouse=false"}, new(false)},
		{[]string{"--repo", "owner/project", "--mouse"}, new(true)},
		{[]string{"--repo", "owner/project", "--mouse=false"}, new(false)},
	} {
		opts, err := parseArgs(tc.args)
		if err != nil {
			t.Fatalf("parseArgs(%q): %v", tc.args, err)
		}
		if (opts.Mouse == nil) != (tc.want == nil) || tc.want != nil && *opts.Mouse != *tc.want {
			t.Fatalf("unexpected mouse configuration for %v", tc.args)
		}
	}
	if _, err := parseArgs([]string{"--repo", "owner/repo", "--mouse=typo"}); err == nil {
		t.Fatal("accepted invalid flag")
	}
}
