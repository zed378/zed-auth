//go:build integration

package token

import (
	"net/http"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/ratelimit"
)

// A refused request must be refused before the code is redeemed, or a client
// that waits as told finds its authorization code already spent.
func TestARateLimitedExchangeDoesNotBurnTheCode(t *testing.T) {
	f := setup(t)
	quotas := ratelimit.NewQuotas(f.rdb, nil, discard()).
		WithQuota(ratelimit.Quota{Limit: 1, Window: time.Hour}, "oauth_token_test")
	f.handler.Quota = quotas

	first := f.exchange(t, f.issueCode(t, nil))
	if first.Code != http.StatusOK || first.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("first exchange = %d, headers %v: %s", first.Code, first.Header(), first.Body.String())
	}

	code := f.issueCode(t, nil)
	refused := f.exchange(t, code)
	if refused.Code != http.StatusTooManyRequests || decode(t, refused)["error"] != ErrTemporarilyUnavailable {
		t.Fatalf("over the bound = %d: %s", refused.Code, refused.Body.String())
	}

	f.handler.Quota = nil
	if retry := f.exchange(t, code); retry.Code != http.StatusOK {
		t.Fatalf("the refused code was burned: %d %s", retry.Code, retry.Body.String())
	}
}
