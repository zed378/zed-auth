//go:build integration

package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/oauth/token"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
	"github.com/zed378/zed-auth/backend/internal/signing"
	"github.com/zed378/zed-auth/backend/internal/social"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

func (f *fixture) bearerFor(t *testing.T, orgID, userID, sessionID string) string {
	t.Helper()
	claims, err := token.AccessTokenClaims(token.Subject{
		Issuer: issuer, Audience: issuer, ClientID: f.clientID,
		OrgID: orgID, UserID: userID, SessionID: sessionID, Scope: []string{"openid"},
	}, time.Now())
	if err != nil {
		t.Fatalf("claims: %v", err)
	}
	payload, err := claims.Encode()
	if err != nil {
		t.Fatalf("encoding: %v", err)
	}
	signed, err := f.signer.SignWithType(payload, signing.TypeAccessToken)
	if err != nil {
		t.Fatalf("signing: %v", err)
	}
	return signed
}

type failingRecorder struct{ err error }

func (f failingRecorder) Write(context.Context, *postgres.Tx, audit.Event) error {
	return f.err
}

func TestAccountIdentitiesLifecycleAndAudit(t *testing.T) {
	f := setup(t)
	bearer, _, _ := f.signIn(t)

	// Allow password + google in org policy (github disallowed).
	f.factory.Exec(
		`UPDATE organizations SET settings = jsonb_set(settings, '{allowed_login_methods}', '["password","google"]'::jsonb) WHERE id = $1`,
		f.orgID)

	// List initially returns empty identities, has_password=true, available_providers=["google"].
	w := f.call(t, bearer, http.MethodGet, "/v1/me/identities", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /v1/me/identities = %d:\n%s", w.Code, w.Body.String())
	}
	var list struct {
		Identities         []map[string]any `json:"identities"`
		AvailableProviders []string         `json:"available_providers"`
		HasPassword        bool             `json:"has_password"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Identities) != 0 || !list.HasPassword || len(list.AvailableProviders) != 1 || list.AvailableProviders[0] != "google" {
		t.Fatalf("unexpected initial list: %+v", list)
	}

	// Disallowed provider returns 403 on link start.
	w = f.call(t, bearer, http.MethodPost, "/v1/me/identities/github/link", "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("disallowed provider start = %d, want 403:\n%s", w.Code, w.Body.String())
	}

	// Allowed provider issues a single-use hosted link-start URL.
	w = f.call(t, bearer, http.MethodPost, "/v1/me/identities/google/link", "")
	if w.Code != http.StatusOK {
		t.Fatalf("allowed provider start = %d, want 200:\n%s", w.Code, w.Body.String())
	}
	var startResp struct {
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &startResp); err != nil {
		t.Fatalf("decode start: %v", err)
	}
	parsed, err := url.Parse(startResp.RedirectURL)
	if err != nil || !strings.HasPrefix(startResp.RedirectURL, issuer+"/login/social/google/link?request=") || parsed.Query().Get("request") == "" {
		t.Fatalf("unexpected redirect_url: %q", startResp.RedirectURL)
	}

	// Insert a Google identity for member and verify list never discloses provider_subject.
	var identityID string
	f.factory.QueryRow(&identityID,
		`INSERT INTO user_identities (user_id, provider, provider_subject) VALUES ($1, 'google', 'secret-google-sub') RETURNING id`,
		f.member)

	w = f.call(t, bearer, http.MethodGet, "/v1/me/identities", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET after link = %d:\n%s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "secret-google-sub") {
		t.Fatal("GET /v1/me/identities leaked provider_subject")
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list after link: %v", err)
	}
	if len(list.Identities) != 1 || list.Identities[0]["id"] != identityID || list.Identities[0]["provider"] != "google" {
		t.Fatalf("unexpected linked identities: %+v", list.Identities)
	}

	// Unlink succeeds because user has a password, and writes user.identity.unlinked.
	w = f.call(t, bearer, http.MethodDelete, "/v1/me/identities/google", "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("DELETE /v1/me/identities/google = %d:\n%s", w.Code, w.Body.String())
	}

	var count int
	f.factory.QueryRow(&count, `SELECT count(*) FROM user_identities WHERE user_id = $1`, f.member)
	if count != 0 {
		t.Fatalf("identity survived DELETE: count=%d", count)
	}

	var eventPayload []byte
	f.factory.QueryRow(&eventPayload,
		`SELECT payload FROM events WHERE event_type = 'user.identity.unlinked' AND actor_user_id = $1 ORDER BY created_at DESC LIMIT 1`,
		f.member)
	var payload map[string]any
	if err := json.Unmarshal(eventPayload, &payload); err != nil {
		t.Fatalf("audit payload decode: %v", err)
	}
	if payload["provider"] != "google" || payload["identity_id"] != identityID || strings.Contains(string(eventPayload), "secret-google-sub") {
		t.Fatalf("unexpected unlink audit payload: %s", eventPayload)
	}

	// Unlinking a second time returns 404.
	w = f.call(t, bearer, http.MethodDelete, "/v1/me/identities/google", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("second DELETE = %d, want 404", w.Code)
	}
}

func TestAccountIdentitiesAbuseCasesAndAuditAtomicity(t *testing.T) {
	f := setup(t)
	bearer, _, sessionID := f.signIn(t)

	// Unauthenticated request refused with 401.
	w := f.call(t, "invalid-token", http.MethodGet, "/v1/me/identities", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET = %d, want 401", w.Code)
	}

	// client_credentials token without a session refused with 403.
	serviceBearer := f.bearerFor(t, f.orgID, f.member, "")
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/v1/me/identities"},
		{http.MethodPost, "/v1/me/identities/google/link"},
		{http.MethodDelete, "/v1/me/identities/google"},
	} {
		w := f.call(t, serviceBearer, tc.method, tc.path, "")
		if w.Code != http.StatusForbidden {
			t.Fatalf("sessionless %s %s = %d, want 403:\n%s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}

	// Crafted provider parameter rejected with 400.
	w = f.call(t, bearer, http.MethodPost, "/v1/me/identities/crafted/link", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("crafted provider link = %d, want 400", w.Code)
	}

	// Cross-user/cross-tenant isolation: another user's identity cannot be listed or removed by member.
	otherUser := f.factory.User(f.orgID, "other@example.test")
	f.factory.Exec(`INSERT INTO user_identities (user_id, provider, provider_subject) VALUES ($1, 'google', 'other-sub')`, otherUser)
	w = f.call(t, bearer, http.MethodDelete, "/v1/me/identities/google", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("deleting another user's provider = %d, want 404", w.Code)
	}
	var otherCount int
	f.factory.QueryRow(&otherCount, `SELECT count(*) FROM user_identities WHERE user_id = $1`, otherUser)
	if otherCount != 1 {
		t.Fatal("other user's identity was deleted")
	}

	// Last-method guard refuses unlinking when member has no password and an active passkey.
	f.factory.Exec(`UPDATE users SET password_hash = NULL WHERE id = $1`, f.member)
	f.factory.Exec(`INSERT INTO user_identities (user_id, provider, provider_subject) VALUES ($1, 'google', 'member-only')`, f.member)
	f.factory.Exec(`INSERT INTO user_mfa_factors (user_id, org_id, type, status, credential_id, public_key, sign_count) VALUES ($1, $2, 'webauthn', 'active', 'c1', 'p1', 0)`, f.member, f.orgID)

	w = f.call(t, bearer, http.MethodDelete, "/v1/me/identities/google", "")
	if w.Code != http.StatusConflict {
		t.Fatalf("unlinking sole primary method with passkey = %d, want 409:\n%s", w.Code, w.Body.String())
	}

	// Audit failure aborts unlink transaction cleanly.
	f.factory.Exec(`INSERT INTO user_identities (user_id, provider, provider_subject) VALUES ($1, 'github', 'member-second')`, f.member)
	savedAudit := f.api.Audit
	f.api.Audit = failingRecorder{err: errors.New("audit down")}
	w = f.call(t, bearer, http.MethodDelete, "/v1/me/identities/github", "")
	f.api.Audit = savedAudit
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("unlink when audit fails = %d, want 500", w.Code)
	}
	var memberIdentities int
	f.factory.QueryRow(&memberIdentities, `SELECT count(*) FROM user_identities WHERE user_id = $1`, f.member)
	if memberIdentities != 2 {
		t.Fatalf("unlink committed despite audit failure: remaining=%d", memberIdentities)
	}

	// Rate limiting on link start returns 429 before issuing handle.
	f.factory.Exec(`UPDATE organizations SET settings = jsonb_set(settings, '{allowed_login_methods}', '["password","google"]'::jsonb) WHERE id = $1`, f.orgID)
	f.api.LinkQuota = ratelimit.NewQuotas(f.rdb, nil, discard()).WithQuota(ratelimit.Quota{Limit: 1, Window: time.Minute}, "acct_link_test")
	if w := f.call(t, bearer, http.MethodPost, "/v1/me/identities/google/link", ""); w.Code != http.StatusOK {
		t.Fatalf("first link start = %d, want 200", w.Code)
	}
	w = f.call(t, bearer, http.MethodPost, "/v1/me/identities/google/link", "")
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("second link start = %d (Retry-After=%q), want 429", w.Code, w.Header().Get("Retry-After"))
	}

	// Linking fails closed with 503 when AccountSettingsURL is unset.
	f.api.AccountSettingsURL = ""
	f.api.LinkQuota = nil
	w = f.call(t, bearer, http.MethodPost, "/v1/me/identities/google/link", "")
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("link start without AccountSettingsURL = %d, want 503", w.Code)
	}
	f.api.AccountSettingsURL = "https://console.example.test/account"

	// Revoked session is rejected even for an unrevoked JWT.
	f.factory.Exec(`UPDATE sessions SET revoked_at = now() WHERE id = $1`, sessionID)
	w = f.call(t, bearer, http.MethodDelete, "/v1/me/identities/github", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session DELETE = %d, want 401", w.Code)
	}
}

type unavailableLinkStarts struct{}

func (unavailableLinkStarts) Issue(context.Context, social.LinkStart) (string, error) {
	return "", social.ErrStateUnavailable
}

func TestAccountIdentitiesFailClosedOnDependencyAndAccountState(t *testing.T) {
	f := setup(t)
	bearer, _, _ := f.signIn(t)
	f.factory.Exec(`UPDATE organizations SET settings = jsonb_set(settings, '{allowed_login_methods}', '["password","google"]'::jsonb) WHERE id = $1`, f.orgID)
	f.factory.Exec(`INSERT INTO user_identities (user_id, provider, provider_subject) VALUES ($1, 'google', 'sub')`, f.member)

	expect := func(step, method, path string, want int) {
		t.Helper()
		if w := f.call(t, bearer, method, path, ""); w.Code != want {
			t.Fatalf("%s: %s %s = %d, want %d:\n%s", step, method, path, w.Code, want, w.Body.String())
		}
	}

	original := *f.api
	f.api.LinkStarts = unavailableLinkStarts{}
	expect("state store down", http.MethodPost, "/v1/me/identities/google/link", http.StatusServiceUnavailable)
	f.api.LinkStarts = original.LinkStarts
	f.api.Policies = nil
	expect("no policy store", http.MethodPost, "/v1/me/identities/google/link", http.StatusServiceUnavailable)
	f.api.Policies = original.Policies
	f.api.Identities = nil
	expect("no identity store", http.MethodGet, "/v1/me/identities", http.StatusInternalServerError)
	expect("no identity store", http.MethodDelete, "/v1/me/identities/google", http.StatusInternalServerError)
	f.api.Identities = original.Identities

	// A still-valid token must not act for an account that has since been deactivated.
	f.factory.Exec(`UPDATE users SET status = 'deactivated' WHERE id = $1`, f.member)
	expect("deactivated", http.MethodPost, "/v1/me/identities/google/link", http.StatusForbidden)
	expect("deactivated", http.MethodDelete, "/v1/me/identities/google", http.StatusForbidden)
	var count int
	f.factory.QueryRow(&count, `SELECT count(*) FROM user_identities WHERE user_id = $1`, f.member)
	if count != 1 {
		t.Fatalf("identity removed for a deactivated account: count=%d", count)
	}
}
