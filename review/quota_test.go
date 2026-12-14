package review

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestQuotaAndTransportErrors(t *testing.T) {
	fakeGitHubCLI(t, `echo '{"resources":{"core":{"limit":5000,"remaining":0,"reset":1800000000},"graphql":{"limit":5000,"remaining":6000}}}'`)
	data, err := ReadAPIQuota(t.Context())
	if err != nil || !data.REST.Valid() || data.GraphQL.Valid() || data.REST.Reset != 1800000000 {
		t.Fatal(data, err)
	}
	for cause, want := range map[string]error{"HTTP 503": ErrGitHubTemporary, "dial tcp: lookup github.com: no such host": ErrGitHubNetwork, "TLS handshake timeout": context.DeadlineExceeded} {
		err := githubReadError(errors.New("exit status 1"), "sensitive text "+cause)
		if !errors.Is(err, want) || strings.Contains(err.Error(), "sensitive") {
			t.Fatal(err)
		}
	}
}
