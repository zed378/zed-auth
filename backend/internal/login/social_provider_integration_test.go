//go:build integration

package login

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/grant"
	"github.com/zed378/zed-auth/backend/internal/oauth/token"
	"github.com/zed378/zed-auth/backend/internal/signing"
	"github.com/zed378/zed-auth/backend/internal/social"
	"github.com/zed378/zed-auth/backend/internal/testsupport"
)

type fixtureSecret string

func (s fixtureSecret) Resolve(config.SecretRef) ([]byte, error) { return []byte(s), nil }

func localAdapter(t *testing.T, cfg social.ProviderConfig, mux *http.ServeMux) *social.Adapter {
	t.Helper()
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)
	dialer := tls.Dialer{Config: server.Client().Transport.(*http.Transport).TLSClientConfig}
	// NewAdapter clones the default transport. Route that clone to the TLS fixture
	// while preserving the adapter's pinned provider hosts and certificate checks.
	previous := http.DefaultTransport
	http.DefaultTransport = &http.Transport{DialTLSContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return dialer.DialContext(ctx, network, server.Listener.Addr().String())
	}}
	defer func() { http.DefaultTransport = previous }()
	adapter, err := social.NewAdapter(cfg, fixtureSecret("fixture"))
	if err != nil {
		t.Fatal(err)
	}
	return adapter
}

func (s *stack) providerLogin(t *testing.T, provider social.Provider, linked, verified bool) (string, *httptest.ResponseRecorder) {
	t.Helper()
	cfg := social.ProviderConfig{Provider: provider, ClientID: "client", ClientSecretRef: "env:TEST_PROVIDER",
		RedirectURI: "https://auth.example.test/login/social/" + string(provider) + "/callback"}
	issuer, authorizeURL := "https://accounts.google.com", "https://accounts.google.com/o/oauth2/v2/auth"
	tokenURL, jwks := "https://oauth2.googleapis.com/token", "https://www.googleapis.com/oauth2/v3/certs"
	subject := "provider-subject"
	switch provider {
	case social.Microsoft:
		cfg.MicrosoftTenantID = "11111111-1111-4111-8111-111111111111"
		base := "https://login.microsoftonline.com/" + cfg.MicrosoftTenantID
		issuer, authorizeURL = base+"/v2.0", base+"/oauth2/v2.0/authorize"
		tokenURL, jwks = base+"/oauth2/v2.0/token", base+"/discovery/v2.0/keys"
	case social.GitHub:
		subject = "123"
		authorizeURL, tokenURL = "https://github.com/login/oauth/authorize", "https://github.com/login/oauth/access_token"
	}
	mux := http.NewServeMux()
	link := ""
	if linked {
		link = subject
	}
	id, cookie, target := s.startProvider(t, provider, localAdapter(t, cfg, mux), link)
	q := target.Query()
	if target.Scheme+"://"+target.Host+target.Path != authorizeURL || q.Get("redirect_uri") != cfg.RedirectURI || q.Get("client_id") != cfg.ClientID {
		t.Fatal("incorrect hosted provider redirect")
	}
	serve := func(endpoint string, value any) {
		mux.HandleFunc(strings.TrimPrefix(endpoint, "https://"), func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(value)
		})
	}
	if provider == social.GitHub {
		serve(tokenURL, map[string]string{"access_token": "fixture", "token_type": "bearer"})
		serve("https://api.github.com/user", map[string]int{"id": 123})
		serve("https://api.github.com/user/emails", []map[string]any{{"email": testEmail, "verified": verified}})
	} else {
		pair, err := signing.Generate(signing.RS256)
		if err != nil {
			t.Fatal(err)
		}
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: pair.Private}, (&jose.SignerOptions{}).WithHeader("kid", pair.KID))
		if err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		compact, err := jwt.Signed(signer).Claims(map[string]any{
			"iss": issuer, "aud": cfg.ClientID, "sub": subject, "tid": cfg.MicrosoftTenantID, "nonce": q.Get("nonce"),
			"iat": now.Unix(), "exp": now.Add(time.Minute).Unix(), "email": testEmail, "email_verified": verified,
		}).Serialize()
		if err != nil {
			t.Fatal(err)
		}
		serve(tokenURL, map[string]string{"id_token": compact})
		serve(issuer+"/.well-known/openid-configuration", map[string]string{"issuer": issuer, "authorization_endpoint": authorizeURL, "token_endpoint": tokenURL, "jwks_uri": jwks})
		serve(jwks, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: pair.Public, KeyID: pair.KID, Algorithm: "RS256", Use: "sig"}}})
	}
	return id, s.socialCallback(provider, cookie, q.Get("state"))
}

func TestSocialEmailCollision(t *testing.T) {
	for _, tc := range []struct {
		provider social.Provider
		verified bool
		reason   string
	}{
		{social.Google, true, "account"},
		{social.Google, false, "provider"},
		{social.Microsoft, false, "account"},
		{social.GitHub, false, "provider"},
	} {
		name := string(tc.provider) + "/unverified"
		if tc.verified {
			name = string(tc.provider) + "/verified"
		}
		t.Run(name, func(t *testing.T) {
			s := setup(t)
			id, w := s.providerLogin(t, tc.provider, false, tc.verified)
			s.checkLocalSignInPrompt(t, id, w)
			var reason string
			s.factory.QueryRow(&reason, `SELECT payload->>'reason' FROM events WHERE event_type='user.login.failed' AND payload->>'provider'=$1`, string(tc.provider))
			if reason != tc.reason {
				t.Errorf("refusal at %q, want %q", reason, tc.reason)
			}
			var users int
			s.factory.QueryRow(&users, `SELECT count(*) FROM users`)
			if users != 1 || strings.Contains(w.Body.String(), testEmail) {
				t.Error("collision created a user or disclosed the local email")
			}
		})
	}
}

func socialSigningKeys(t *testing.T) *signing.Cache {
	t.Helper()
	pair, err := signing.Generate(signing.RS256)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := sql.Open("pgx", testsupport.Start(t).OwnerDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = owner.Close() })
	store := signing.NewStore(owner, fixtureSecret(pair.PrivatePEM), signing.PurposeOIDC)
	if err := store.Insert(t.Context(), pair, "file:fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Rotate(t.Context()); err != nil {
		t.Fatal(err)
	}
	return signing.NewCache(func() (*signing.KeySet, error) { return store.Load(t.Context()) }, time.Minute)
}

func (s *stack) socialTokens(t *testing.T, code string) (token.Claims, token.Claims) {
	t.Helper()
	keys := socialSigningKeys(t)
	h := token.Handler{
		Issuer: s.login.Social.Issuer, Clients: s.auth.Clients.(clientLookup), Codes: s.codes,
		Signer: signing.NewSigner(keys), Roles: grant.NewTokenClaims(s.db), DB: s.db,
		Audit: s.login.Audit.(*audit.Writer), Log: discard(), Sessions: s.sessions, Refresh: token.NewRefreshStore(),
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {"https://app.example.com/cb"},
		"code_verifier": {"dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"}}
	r := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetBasicAuth(url.QueryEscape(s.appID), url.QueryEscape(s.appSecret.Reveal()))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var tokens struct {
		ID     string `json:"id_token"`
		Access string `json:"access_token"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &tokens) != nil {
		t.Fatalf("authorization code exchange: HTTP %d", w.Code)
	}
	claims := func(raw, typ string) token.Claims {
		payload, err := signing.NewVerifier(keys).Verify(raw, typ)
		if err != nil {
			t.Fatal(err)
		}
		var c token.Claims
		if err := json.Unmarshal(payload, &c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	return claims(tokens.ID, signing.TypeJWT), claims(tokens.Access, signing.TypeAccessToken)
}

func TestSocialAdapterToIssuedTokens(t *testing.T) {
	for _, provider := range []social.Provider{social.Google, social.Microsoft, social.GitHub} {
		t.Run(string(provider), func(t *testing.T) {
			s := setup(t)
			s.factory.Exec(`INSERT INTO roles (org_id, project_id, key, display_name) VALUES ($1,$2,'cashier','Cashier')`, s.orgID, s.projectID)
			s.factory.Exec(`INSERT INTO user_grants (user_id, project_id, org_id, role_keys) VALUES ($1,$2,$3,'{cashier}')`, s.userID, s.projectID, s.orgID)
			_, w := s.providerLogin(t, provider, true, true)
			target, err := w.Result().Location()
			if w.Code != http.StatusFound || err != nil || target.Scheme+"://"+target.Host+target.Path != "https://app.example.com/cb" || target.Query().Get("state") != "state-value" || target.Query().Get("code") == "" {
				t.Fatalf("expected client redirect with authorization code and state, got HTTP %d", w.Code)
			}
			current := s.socialSession(t, w)
			id, access := s.socialTokens(t, target.Query().Get("code"))
			for _, c := range []token.Claims{id, access} {
				if c["sub"] != s.userID || c["org_id"] != s.orgID || c["sid"] != current.ID {
					t.Error("token did not identify the linked local user and session")
				}
			}
			if !reflect.DeepEqual(id["amr"], []any{string(provider)}) {
				t.Errorf("ID token amr did not identify %s alone", provider)
			}
			want := map[string]any{"cashier": map[string]any{"org_id": s.orgID}}
			if !reflect.DeepEqual(access[token.RoleClaimNamespace(s.projectID)], want) || access[token.ManagerRoleClaim] != nil {
				t.Error("access token did not carry exactly the local cashier grant")
			}
		})
	}
}
