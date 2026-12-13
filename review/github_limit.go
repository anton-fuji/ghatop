package review

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type rateLimitError struct{ reset time.Time }

func (*rateLimitError) Error() string { return "GitHub API rate limited" }

// RateLimitReset reports whether GitHub rejected the request for exceeding a
// rate limit. A zero time means the server did not provide a retry deadline.
func RateLimitReset(err error) (time.Time, bool) {
	if err == nil {
		return time.Time{}, false
	}
	var limit *rateLimitError
	if errors.As(err, &limit) {
		return limit.reset, true
	}
	// Custom sources can return a plain CLI diagnostic.
	reset, limited, _ := parseLimit(err.Error(), time.Now())
	return reset, limited
}

var (
	primaryLimit   = regexp.MustCompile(`(?i)\b(?:rate[- ]limit (?:already )?exceeded|rate_limited)\b`)
	secondaryLimit = regexp.MustCompile(`(?i)\b(?:secondary rate limit|abuse detection)\b`)
	tooMany        = regexp.MustCompile(`(?i)\b(?:http(?:/[0-9.]+)?(?: status)?[: ]+429|too many requests|rate[- ]limited)\b`)
	forbidden      = regexp.MustCompile(`(?i)\bhttp(?:/[0-9.]+)?(?: status)?[: ]+403\b`)
	retryAfter     = regexp.MustCompile(`(?i)\bretry-after[ \t]*[:=][ \t]*([^\r\n]+)`)
	resetHeader    = regexp.MustCompile(`(?i)\bx-ratelimit-reset[ \t]*[:=][ \t]*([0-9]+)\b`)
	exhausted      = regexp.MustCompile(`(?i)\bx-ratelimit-remaining[ \t]*[:=][ \t]*0\b`)
)

// A bare 403 can indicate missing permissions. A secondary limit can occur
// with plenty of primary quota remaining, so don't use that bucket's reset.
func parseLimit(msg string, now time.Time) (reset time.Time, limited, primary bool) {
	primary = exhausted.MatchString(msg) || primaryLimit.MatchString(msg)
	secondary := secondaryLimit.MatchString(msg)
	retry := retryAfter.FindStringSubmatch(msg)
	if !primary && !secondary && !tooMany.MatchString(msg) && !(retry != nil && forbidden.MatchString(msg)) {
		return time.Time{}, false, false
	}
	if retry != nil {
		value := strings.TrimSpace(retry[1])
		first, _, _ := strings.Cut(value, " ")
		if seconds, err := strconv.ParseUint(first, 10, 32); err == nil && seconds > 0 {
			return now.Add(time.Duration(seconds) * time.Second), true, false
		}
		if date, err := time.Parse(time.RFC1123, value); err == nil && date.After(now) {
			return date, true, false
		}
	}
	if secondary {
		return time.Time{}, true, false
	}
	if match := resetHeader.FindStringSubmatch(msg); match != nil {
		if epoch, err := strconv.ParseInt(match[1], 10, 64); err == nil {
			if deadline := time.Unix(epoch, 0); deadline.After(now) {
				return deadline, true, false
			}
		}
	}
	return time.Time{}, true, primary
}

// GitHub can report GraphQL errors in a successful HTTP response. Only inspect
// structured errors, never match text in PR titles, comments or job output.
func limitResponse(data []byte) string {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || len(data) > 64<<10 || data[0] != '{' {
		return ""
	}
	var response struct {
		Message string
		Errors  []struct{ Type, Message string }
	}
	if json.Unmarshal(data, &response) != nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(response.Message)
	for _, e := range response.Errors {
		b.WriteString("\n" + e.Type + " " + e.Message)
	}
	return b.String()
}

func githubLimit(ctx context.Context, bucket, diagnostic string, data []byte) error {
	reset, limited, primary := parseLimit(diagnostic+"\n"+limitResponse(data), time.Now())
	if !limited {
		return nil
	}
	if primary && reset.IsZero() && ctx.Err() == nil {
		reset = quotaReset(ctx, bucket)
	}
	return &rateLimitError{reset}
}

// gh normally omits response headers. Only make a single read after a
// confirmed primary limit, never on ordinary polls or secondary throttling.
func quotaReset(ctx context.Context, bucket string) time.Time {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gh", "api", "rate_limit").Output()
	var response struct {
		Resources map[string]struct {
			Remaining *int
			Reset     int64
		}
	}
	if err != nil || json.Unmarshal(out, &response) != nil {
		return time.Time{}
	}
	r := response.Resources[bucket]
	if r.Remaining != nil && *r.Remaining == 0 && r.Reset > time.Now().Unix() {
		return time.Unix(r.Reset, 0)
	}
	return time.Time{}
}
