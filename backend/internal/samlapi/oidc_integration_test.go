//go:build integration

package samlapi

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/redis/go-redis/v9"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/login"
	"github.com/zed378/zed-auth/backend/internal/oauth/authorize"
	"github.com/zed378/zed-auth/backend/internal/oauth/client"
	"github.com/zed378/zed-auth/backend/internal/session"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"github.com/zed378/zed-auth/backend/internal/testsupport"
)

type oidcClients struct {
	store *client.Store
	db    *postgres.DB
}

func (c oidcClients) ByClientID(ctx context.Context, id string) (client.Application, error) {
	return c.store.ByClientID(ctx, c.db, id)
}

func TestSAMLReusesHostedOIDCLogin(t *testing.T) {
	f := setupSSO(t, nil, nil, false)
	f.factory.Exec(`UPDATE applications SET type = 'saml' WHERE id = $1`, f.reg.ApplicationID)
	const callback = "https://rp.example.test/cb"
	var appID string
	f.factory.QueryRow(&appID, `INSERT INTO applications (project_id, org_id, name, type, redirect_uris, grant_types)
		SELECT project_id, org_id, 'OIDC', 'web', ARRAY[$2::text], '{authorization_code}'
		FROM applications WHERE id = $1 RETURNING id`, f.reg.ApplicationID, callback)
	password := rand.Text()
	hash, err := authn.Hash(password)
	if err != nil {
		t.Fatal(err)
	}
	f.factory.Exec(`UPDATE users SET password_hash = $2 WHERE id = $1`, f.userID, hash)

	rdb := redis.NewClient(&redis.Options{Addr: testsupport.Start(t).RedisAddr})
	t.Cleanup(func() { _ = rdb.Close() })
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	auditor := audit.NewWriter(f.db, log, nil)
	sessions := session.NewManager(f.db, session.NewCache(rdb, nil), auditor, log)
	f.handler.Sessions = sessions
	codes := authorize.NewStore(rdb)
	oauth := &authorize.Handler{
		Clients: oidcClients{client.NewStore(auditor), f.db}, Sessions: sessions, Store: codes,
		DB: f.db, Log: log, LoginPath: login.Path, Policy: session.DefaultPolicy,
	}
	mux := http.NewServeMux()
	mux.Handle("/oauth/authorize", oauth)
	mux.Handle(login.Path, &login.Handler{
		Authorization: NewDispatcher(oauth, f.handler), Sessions: sessions, Users: authn.NewUserStore(),
		Policies: authn.NewPolicyStore(log), Brandings: login.NewBrandingStore(),
		DB: f.db, Audit: auditor, Log: log, Policy: session.DefaultPolicy,
	})
	mux.HandleFunc("/saml/sso", f.handler.SSORedirect)
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	browser := server.Client()
	browser.Jar, _ = cookiejar.New(nil)
	browser.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) == 1 && via[0].URL.Path == "/oauth/authorize" && req.URL.Path == login.Path {
			return nil
		}
		return http.ErrUseLastResponse
	}
	query := url.Values{
		"client_id": {appID}, "redirect_uri": {callback}, "response_type": {"code"},
		"scope": {"openid"}, "state": {"oidc-state"}, "code_challenge_method": {"S256"},
		"code_challenge": {"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"},
	}
	page, err := browser.Get(server.URL + "/oauth/authorize?" + query.Encode())
	if err != nil {
		t.Fatal(err)
	}
	page.Body.Close()
	form := url.Values{"request": {page.Request.URL.Query().Get("request")}, "email": {"budi@company.test"}, "password": {password}}
	for _, cookie := range page.Cookies() {
		if cookie.Name == login.CSRFCookieName {
			form.Set("csrf_token", cookie.Value)
		}
	}
	result, err := browser.PostForm(server.URL+login.Path, form)
	if err != nil {
		t.Fatal(err)
	}
	result.Body.Close()
	target, err := result.Location()
	if err != nil || target.Scheme+"://"+target.Host+target.Path != callback {
		t.Fatalf("OIDC login did not reach the callback (status %d)", result.StatusCode)
	}
	code, err := codes.RedeemCode(t.Context(), target.Query().Get("code"))
	if err != nil || code.UserID != f.userID || code.SessionID == "" {
		t.Fatal("OIDC did not issue a code for the signed-in user's session")
	}

	request := authnRequestFor("_after_oidc", f.reg.EntityID, "")
	delivery, err := browser.Get(server.URL + "/saml/sso?SAMLRequest=" + url.QueryEscape(deflateEncode(t, request)))
	if err != nil {
		t.Fatal(err)
	}
	defer delivery.Body.Close()
	if delivery.StatusCode != http.StatusOK {
		t.Fatalf("SAML should answer without another login, got %d", delivery.StatusCode)
	}
	body, err := io.ReadAll(delivery.Body)
	if err != nil {
		t.Fatal(err)
	}
	statement := f.assertionFrom(t, string(body)).Element().FindElement("./AuthnStatement")
	if statement == nil || statement.SelectAttrValue("SessionIndex", "") != code.SessionID {
		t.Fatal("signed SAML statement did not reference the OIDC session")
	}
}
