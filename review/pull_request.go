package review

import (
	"strings"
	"time"
)

type Check struct {
	Name     string
	State    Filter
	Workflow string
	RunID    int64
	JobID    int64
	URL      string
	Outcome  string
}

type PR struct {
	CrossRepository                bool
	Number                         int
	Title, Author, Head, Base, URL string
	HeadOID                        string
	Reviewers                      []string
	Checks                         []Check
	Workflows                      []Workflow
	Draft                          bool
	ReviewDecision, MergeState     string
	Labels, Assignees              []string
	ChangedFiles, Added, Deleted   int
	HasDiffStats                   bool
	UpdatedAt                      time.Time
}

func (pr PR) State() Filter {
	if len(pr.Checks) == 0 {
		return Pending
	}
	state := Passing
	for _, check := range pr.Checks {
		if check.State == Failing {
			return Failing
		}
		if check.State == Pending {
			state = Pending
		}
	}
	return state
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func checkState(state string) Filter {
	switch strings.ToUpper(state) {
	case "SUCCESS", "NEUTRAL", "SKIPPED":
		return Passing
	case "FAILURE", "ERROR", "TIMED_OUT", "ACTION_REQUIRED", "CANCELLED", "STALE", "STARTUP_FAILURE":
		return Failing
	default:
		return Pending
	}
}
