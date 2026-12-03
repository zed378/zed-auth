package token

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/zed378/zed-auth/backend/internal/oauth/client"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
)

// ClientQuota counts one request against a client's allowance.
type ClientQuota interface {
	Consume(ctx context.Context, clientID string, now time.Time) ratelimit.Verdict
}

// spendClientQuota counts an AUTHENTICATED request and sets the rate limit
// headers. It must run after client authentication and before anything that
// consumes a code or a refresh token, so a refused request can be retried.
//
// Public clients are not counted. They prove nothing, so their allowance would
// belong to whoever read the client id out of a browser URL.
func spendClientQuota(
	ctx context.Context, w http.ResponseWriter, quota ClientQuota, app client.Application, now time.Time,
) error {
	if quota == nil || !app.Type.IsConfidential() {
		return nil
	}
	v := quota.Consume(ctx, app.ID, now)

	h := w.Header()
	h.Set("X-RateLimit-Limit", strconv.Itoa(v.Limit))
	h.Set("X-RateLimit-Remaining", strconv.Itoa(v.Remaining))
	h.Set("X-RateLimit-Reset", strconv.FormatInt(v.Reset.Unix(), 10))
	if v.Allowed {
		return nil
	}

	// Whole seconds, rounded up: zero would invite an immediate retry.
	wait := int64((v.RetryAfter + time.Second - 1) / time.Second)
	h.Set("Retry-After", strconv.FormatInt(max(wait, 1), 10))
	return Error{
		Code: ErrTemporarilyUnavailable, Status: http.StatusTooManyRequests,
		Description: "too many requests from this client; retry later",
	}
}
