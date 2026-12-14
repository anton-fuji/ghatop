package review

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"time"
)

// Quota is a point-in-time observation, not a prediction of secondary limits.
type Quota struct {
	Remaining *int
	Limit     int
	Reset     int64
}

func (q Quota) Valid() bool {
	return q.Remaining != nil && q.Limit > 0 && *q.Remaining >= 0 && *q.Remaining <= q.Limit
}

type APIQuota struct {
	REST    Quota `json:"core"`
	GraphQL Quota `json:"graphql"`
}

// ReadAPIQuota never forwards raw CLI diagnostics or credentials to the UI.
func ReadAPIQuota(ctx context.Context) (APIQuota, error) {
	cmd := exec.CommandContext(ctx, "gh", "api", "rate_limit")
	cmd.Env = append(cmd.Environ(), "GH_PROMPT_DISABLED=1", "GH_PAGER=cat")
	cmd.WaitDelay = 500 * time.Millisecond
	var diag ghDiagnostic
	cmd.Stderr = &diag
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return APIQuota{}, ctx.Err()
	}
	if err != nil {
		// Avoid calling quotaReset recursively when this endpoint itself is limited.
		if reset, limited, _ := parseLimit(diag.String()+"\n"+limitResponse(data), time.Now()); limited {
			return APIQuota{}, &rateLimitError{reset}
		}
		return APIQuota{}, githubReadError(err, diag.String())
	}
	var response struct{ Resources APIQuota }
	if json.Unmarshal(data, &response) != nil || (!response.Resources.REST.Valid() && !response.Resources.GraphQL.Valid()) {
		return APIQuota{}, errors.New("GitHub API quota unavailable")
	}
	return response.Resources, nil
}
