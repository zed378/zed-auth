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

// spendIPQuota counts a failed authentication or an authenticated public-client
// request against its network allowance.
func spendIPQuota(
	ctx context.Context, w http.ResponseWriter, quota ClientQuota, address string, now time.Time,
) error {
	network := ratelimit.NetworkOf(address)
	if quota == nil || network == "" {
		return nil
	}
	return spendQuota(ctx, w, quota, network, now, "this address")
}

// spendClientQuota counts an authenticated confidential-client request before
// any code or refresh token is consumed. Public clients use the IP quota.
func spendClientQuota(
	ctx context.Context, w http.ResponseWriter, quota ClientQuota, app client.Application, now time.Time,
) error {
	if quota == nil || !app.Type.IsConfidential() {
		return nil
	}
	return spendQuota(ctx, w, quota, app.ID, now, "this client")
}

func spendQuota(
	ctx context.Context, w http.ResponseWriter, quota ClientQuota, key string, now time.Time, subject string,
) error {
	v := quota.Consume(ctx, key, now)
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
		Description: "too many requests from " + subject + "; retry later",
	}
}
