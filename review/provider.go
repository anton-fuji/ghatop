package review

import (
	"context"
	"fmt"
)

// Source retrieves the current PRs for a view.
type Source func(context.Context, View) ([]PR, error)

type demoFixtures struct {
	prs              func(string) []PR
	conversation     func(PR) Conversation
	files            func(int) []ChangedFile
	jobLog           func(Check) JobLog
	history          func(Workflow) History
	previousAttempts func(History, Workflow) (History, error)
	replay           func(Workflow) Replay
}

// ResolveSource finds a registered source or a built-in implementation.
func ResolveSource(name string, sources map[string]Source) (Source, error) {
	if source := sources[name]; source != nil {
		return source, nil
	}
	switch {
	case DemoEnabled && name == "demo":
		return func(_ context.Context, view View) ([]PR, error) { return fixtures.prs(view.Locale), nil }, nil
	case name == "github":
		return fetchGitHub, nil
	default:
		return nil, fmt.Errorf("unregistered source %q", name)
	}
}
