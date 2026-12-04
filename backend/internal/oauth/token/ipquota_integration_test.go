//go:build integration

package token

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/oauth/authorize"
	"github.com/zed378/zed-auth/backend/internal/oauth/client"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

func TestExhaustedIPQuotaDoesNotRefuseConfidentialClient(t *testing.T) {
	f := setup(t)
	quota := ratelimit.NewQuotas(f.rdb, nil, discard()).
		WithQuota(ratelimit.Quota{Limit: 1, Window: time.Hour}, "oauth_token_ip_test")
	f.handler.IPQuota = quota
	f.handler.ClientIP = func(*http.Request) string { return "192.0.2.20" }

	failed := f.post(t, url.Values{
		"grant_type": {GrantClientCredentials},
		"client_id":  {"unknown-client"},
	}, false)
	if failed.Code != http.StatusUnauthorized {
		t.Fatalf("failed authentication = %d: %s", failed.Code, failed.Body.String())
	}

	success := f.post(t, url.Values{"grant_type": {GrantClientCredentials}}, true)
	if success.Code != http.StatusOK {
		t.Fatalf("confidential client was refused from exhausted IP: %d %s", success.Code, success.Body.String())
	}
}

func TestPublicClientIPRefusalDoesNotBurnAuthorizationCode(t *testing.T) {
	f := setup(t)
	var public client.Record
	if err := f.db.WithTenant(context.Background(), f.orgID, func(tx *postgres.Tx) error {
		var err error
		public, _, err = f.clients.Create(context.Background(), tx, client.Application{
			OrgID: f.orgID, ProjectID: f.projectID, Name: "public browser",
			Type:         client.TypeSPA,
			GrantTypes:   []string{GrantAuthorizationCode, GrantRefreshToken},
			RedirectURIs: []string{"https://public.example.com/cb"},
		}, "")
		return err
	}); err != nil {
		t.Fatalf("creating public client: %v", err)
	}

	f.handler.IPQuota = ratelimit.NewQuotas(f.rdb, nil, discard()).
		WithQuota(ratelimit.Quota{Limit: 1, Window: time.Hour}, "oauth_token_ip_test")
	f.handler.ClientIP = func(*http.Request) string { return "192.0.2.21" }

	failed := f.post(t, url.Values{
		"grant_type": {GrantClientCredentials},
		"client_id":  {"unknown-client"},
	}, false)
	if failed.Code != http.StatusUnauthorized {
		t.Fatalf("failed authentication = %d: %s", failed.Code, failed.Body.String())
	}

	code := f.issueCode(t, func(code *authorize.Code) {
		code.ClientID = public.ID
		code.RedirectURI = "https://public.example.com/cb"
	})
	form := url.Values{
		"grant_type":    {GrantAuthorizationCode},
		"client_id":     {public.ID},
		"code":          {code},
		"redirect_uri":  {"https://public.example.com/cb"},
		"code_verifier": {f.verifier},
	}
	exchange := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		return w
	}

	refused := exchange()
	if refused.Code != http.StatusTooManyRequests || decode(t, refused)["error"] != ErrTemporarilyUnavailable {
		t.Fatalf("public exchange over bound = %d: %s", refused.Code, refused.Body.String())
	}

	f.handler.IPQuota = nil
	if retried := exchange(); retried.Code != http.StatusOK {
		t.Fatalf("refused public exchange burned its code: %d %s", retried.Code, retried.Body.String())
	}
}
