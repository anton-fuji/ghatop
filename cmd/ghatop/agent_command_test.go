package main

import (
	"testing"
	"time"
)

func TestAgentCommandFlag(t *testing.T) {
	dir := doctorEnvironment(t)
	doctorFake(t, dir, "git", "echo 'fatal: not a git repository' >&2; exit 128")
	for _, args := range [][]string{
		{"demo", "--agent-command", "adapter"},
		{"--repo", "team/project", "--agent-command="},
		{"--repo", "team/project", "--agent-command", "adapter", "--agent", "auto"},
		{"--repo", "team/project", "--agent-command", "adapter", "--agent="},
		{"--agent-command", "adapter"},
	} {
		if _, err := parseArgs(args); err == nil || err == errOfferDemo {
			t.Fatalf("accepted invalid flags %v: %v", args, err)
		}
	}
	for _, prefix := range [][]string{nil, {"github"}} {
		opts, err := parseArgs(append(prefix, "--repo", "team/project", "--agent-command", "/some path/adapter", "--watch-ci", "15s"))
		if err != nil || opts.AgentCommand != "/some path/adapter" || opts.Agent != "" || opts.WatchCI != 15*time.Second {
			t.Fatalf("agent flags: %+v %v", opts, err)
		}
	}
}
