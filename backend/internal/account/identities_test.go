package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/api"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
	"github.com/zed378/zed-auth/backend/internal/social"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

type fakeLinkStarts struct{ handle string }

func (f fakeLinkStarts) Issue(context.Context, social.LinkStart) (string, error) {
	return f.handle, nil
}

type fakeIdentities struct{}

func (fakeIdentities) ListForUser(context.Context, *postgres.Tx, string) ([]social.Identity, error) {
	return nil, nil
}

func (fakeIdentities) UnlinkByProvider(context.Context, *postgres.Tx, string, social.Provider) (social.Identity, error) {
	return social.Identity{}, social.ErrNotFound
}

type fakeAccountQuota struct{ allowed bool }

func (q fakeAccountQuota) Consume(context.Context, string, time.Time) ratelimit.Verdict {
	return ratelimit.Verdict{Allowed: q.allowed, RetryAfter: 30 * time.Second}
}

func assertFaultClass(t *testing.T, err error, want management.Class) {
	t.Helper()
	var fault management.Fault
	if !errors.As(err, &fault) {
		t.Fatalf("expected management.Fault, got %T: %v", err, err)
	}
	if fault.Class != want {
		t.Fatalf("fault class = %v, want %v (message=%q reason=%q)", fault.Class, want, fault.Message, fault.Reason)
	}
}

type fakeVerifier []byte

func (v fakeVerifier) Verify(string, string) ([]byte, error) { return v, nil }

type noGrants struct{}

func (noGrants) GrantsFor(context.Context, *postgres.DB, string) ([]management.Grant, error) {
	return nil, nil
}

// signedIn returns the context a self-scoped route hands its handler, built by the real middleware.
func signedIn(t *testing.T, sessionID string) context.Context {
	t.Helper()
	now := time.Now()
	claims, err := json.Marshal(map[string]any{
		"iss": "https://auth.example.test", "aud": "https://auth.example.test",
		"sub": "11111111-1111-4111-8111-111111111111", "org_id": "22222222-2222-4222-8222-222222222222",
		"sid": sessionID, "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	m := &management.Middleware{Issuer: "https://auth.example.test", Verifier: fakeVerifier(claims), Grants: noGrants{}}
	var got context.Context
	request := httptest.NewRequest(http.MethodGet, "/v1/me/identities", nil)
	request.Header.Set("Authorization", "Bearer test")
	m.Require(management.Requirement{Role: management.Member, Scope: management.ScopeSelf},
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Context() }),
	).ServeHTTP(httptest.NewRecorder(), request)
	if got == nil {
		t.Fatal("the middleware refused the test caller")
	}
	return got
}

func TestIdentityEndpointsRequireSession(t *testing.T) {
	h := &Handler{
		Identities:         fakeIdentities{},
		LinkStarts:         fakeLinkStarts{handle: "tok"},
		Issuer:             "https://auth.example.test",
		AccountSettingsURL: "https://console.example.test/account",
		EnabledProviders:   []social.Provider{social.Google},
	}

	// Token without a session (e.g., client_credentials) cannot list, start, or unlink.
	ctx := signedIn(t, "")

	_, err := h.ListMyIdentities(ctx, api.ListMyIdentitiesRequestObject{})
	assertFaultClass(t, err, management.Forbidden)

	_, err = h.StartMyIdentityLink(ctx, api.StartMyIdentityLinkRequestObject{Provider: api.SocialProvider("google")})
	assertFaultClass(t, err, management.Forbidden)

	_, err = h.UnlinkMyIdentity(ctx, api.UnlinkMyIdentityRequestObject{Provider: api.SocialProvider("google")})
	assertFaultClass(t, err, management.Forbidden)
}

func TestIdentityEndpointsRejectUnsupportedProvidersAndUnconfiguredLinking(t *testing.T) {
	ctx := signedIn(t, "33333333-3333-4333-8333-333333333333")

	h := &Handler{
		Identities:         fakeIdentities{},
		LinkStarts:         fakeLinkStarts{handle: "tok"},
		Issuer:             "https://auth.example.test",
		AccountSettingsURL: "", // Unset -> linking must fail closed.
		EnabledProviders:   []social.Provider{social.Google},
	}

	// Unsupported provider rejected on start and unlink.
	for _, bad := range []string{"", "okta", "Google", "google/../evil"} {
		_, err := h.StartMyIdentityLink(ctx, api.StartMyIdentityLinkRequestObject{Provider: api.SocialProvider(bad)})
		assertFaultClass(t, err, management.Invalid)

		_, err = h.UnlinkMyIdentity(ctx, api.UnlinkMyIdentityRequestObject{Provider: api.SocialProvider(bad)})
		assertFaultClass(t, err, management.Invalid)
	}

	// AccountSettingsURL unset fails closed with Unavailable.
	_, err := h.StartMyIdentityLink(ctx, api.StartMyIdentityLinkRequestObject{Provider: api.SocialProvider("google")})
	assertFaultClass(t, err, management.Unavailable)

	// Unconfigured provider fails closed with Unavailable even when URL is set.
	h.AccountSettingsURL = "https://console.example.test/account"
	_, err = h.StartMyIdentityLink(ctx, api.StartMyIdentityLinkRequestObject{Provider: api.SocialProvider("github")})
	assertFaultClass(t, err, management.Unavailable)

	// Per-account rate limit enforces 429 before DB/Redis state issue.
	h.LinkQuota = fakeAccountQuota{allowed: false}
	_, err = h.StartMyIdentityLink(ctx, api.StartMyIdentityLinkRequestObject{Provider: api.SocialProvider("google")})
	assertFaultClass(t, err, management.RateLimited)
}
