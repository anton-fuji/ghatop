package review

import (
	"context"
	"fmt"
)

// Source retrieves the current PRs for a view.
type Source func(context.Context, View) ([]PR, error)

// ResolveSource finds a registered source or uses the built-in demo or GitHub implementation.
func ResolveSource(name string, sources map[string]Source) (Source, error) {
	if source := sources[name]; source != nil {
		return source, nil
	}
	switch name {
	case "demo":
		return func(_ context.Context, view View) ([]PR, error) { return demoPRs(view.Locale), nil }, nil
	case "github":
		return fetchGitHub, nil
	default:
		return nil, fmt.Errorf("unregistered source %q", name)
	}
}
