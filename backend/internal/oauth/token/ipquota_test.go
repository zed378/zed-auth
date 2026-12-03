package token

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/oauth/client"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
)

func TestSpendIPQuotaGroupsIPv6AndRefusesWithStandardHeaders(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 30, 0, time.UTC)
	quota := &countingQuota{limit: 1}

	first := httptest.NewRecorder()
	if err := spendIPQuota(context.Background(), first, quota, "2001:db8:1:2::1", now); err != nil {
		t.Fatalf("first address refused: %v", err)
	}
	second := httptest.NewRecorder()
	err := spendIPQuota(context.Background(), second, quota, "2001:db8:1:2:ffff::1", now)
	got, ok := err.(Error)
	if !ok || got.Status != http.StatusTooManyRequests || got.Code != ErrTemporarilyUnavailable {
		t.Fatalf("second address refusal = %#v", err)
	}
	if len(quota.seen) != 1 || quota.seen[ratelimit.NetworkOf("2001:db8:1:2::1")] != 2 {
		t.Fatalf("IPv6 addresses did not share one /64 counter: %#v", quota.seen)
	}
	for key, want := range map[string]string{
		"X-RateLimit-Limit":     "1",
		"X-RateLimit-Remaining": "0",
		"Retry-After":           "30",
	} {
		if got := second.Header().Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	if second.Header().Get("X-RateLimit-Reset") == "" {
		t.Error("refusal omitted X-RateLimit-Reset")
	}
}

func TestSpendIPQuotaSkipsEmptyAddressAndNilQuota(t *testing.T) {
	quota := &countingQuota{limit: 1}
	for _, tc := range []struct {
		name  string
		quota ClientQuota
		ip    string
	}{
		{name: "empty address", quota: quota},
		{name: "nil quota", quota: nil, ip: "192.0.2.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			if err := spendIPQuota(context.Background(), w, tc.quota, tc.ip, time.Now()); err != nil {
				t.Fatalf("skipped quota returned error: %v", err)
			}
			if w.Header().Get("X-RateLimit-Limit") != "" {
				t.Fatalf("skipped quota set headers: %v", w.Header())
			}
		})
	}
	if len(quota.seen) != 0 {
		t.Fatalf("empty address was counted: %#v", quota.seen)
	}
}

type ipTestClients struct {
	app       client.Application
	creds     client.Credentials
	lookupErr error
	credErr   error
}

func (c ipTestClients) ByClientID(context.Context, string) (client.Application, error) {
	return c.app, c.lookupErr
}
func (c ipTestClients) CredentialsFor(context.Context, client.Application) (client.Credentials, error) {
	return c.creds, c.credErr
}

func TestAuthenticationFailuresUseIPQuotaAndShareNoConfidentialAllowance(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 30, 0, time.UTC)
	quota := &countingQuota{limit: 1}
	h := &Handler{
		Clients:  ipTestClients{lookupErr: client.ErrNotFound},
		IPQuota:  quota,
		ClientIP: func(*http.Request) string { return "192.0.2.10" },
		Now:      func() time.Time { return now },
	}
	call := func(form string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	first := call("grant_type=client_credentials&client_id=unknown")
	if first.Code != http.StatusUnauthorized || first.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("first failed authentication = %d, headers %v, body %s", first.Code, first.Header(), first.Body.String())
	}
	second := call("grant_type=client_credentials&client_id=unknown")
	if second.Code != http.StatusTooManyRequests || second.Header().Get("Retry-After") == "" {
		t.Fatalf("exhausted failed authentication = %d, headers %v, body %s", second.Code, second.Header(), second.Body.String())
	}
	if !strings.Contains(second.Body.String(), ErrTemporarilyUnavailable) {
		t.Fatalf("refusal body = %s", second.Body.String())
	}

	// A correct confidential client from that exhausted address does not
	// consult or spend the IP allowance.
	h.Clients = ipTestClients{
		app: client.Application{
			ID: lifeClientID, Type: client.TypeWeb, GrantTypes: []string{GrantAuthorizationCode},
		},
		creds: client.Credentials{Hash: client.Hash(lifeSecret)},
	}
	confidential := call("grant_type=client_credentials&client_id=" + lifeClientID + "&client_secret=" + lifeSecret)
	if confidential.Code != http.StatusBadRequest || strings.Contains(confidential.Body.String(), ErrTemporarilyUnavailable) {
		t.Fatalf("confidential client was refused by IP quota: %d %s", confidential.Code, confidential.Body.String())
	}
	if len(quota.seen) != 1 {
		t.Fatalf("confidential request spent IP allowance: %v", quota.seen)
	}
}

func TestMissingAndConflictingCredentialsSpendIPQuota(t *testing.T) {
	quota := &countingQuota{limit: 1}
	h := &Handler{
		Clients: ipTestClients{
			app:   client.Application{ID: lifeClientID, Type: client.TypeWeb},
			creds: client.Credentials{Hash: client.Hash(lifeSecret)},
		},
		IPQuota:  quota,
		ClientIP: func(*http.Request) string { return "192.0.2.13" },
	}

	missing := httptest.NewRequest(http.MethodPost, "/oauth/token",
		strings.NewReader("grant_type=client_credentials&client_id="+lifeClientID))
	missing.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	missingResult := httptest.NewRecorder()
	h.ServeHTTP(missingResult, missing)
	if missingResult.Code != http.StatusUnauthorized || missingResult.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("missing secret = %d headers %v: %s",
			missingResult.Code, missingResult.Header(), missingResult.Body.String())
	}

	conflicting := httptest.NewRequest(http.MethodPost, "/oauth/token",
		strings.NewReader("grant_type=client_credentials&client_secret=other"))
	conflicting.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	conflicting.SetBasicAuth(lifeClientID, lifeSecret)
	conflictingResult := httptest.NewRecorder()
	h.ServeHTTP(conflictingResult, conflicting)
	if conflictingResult.Code != http.StatusTooManyRequests {
		t.Fatalf("conflicting credentials were not charged: %d headers %v",
			conflictingResult.Code, conflictingResult.Header())
	}
}

func TestUnknownAndWrongSecretResponsesHaveIdenticalQuotaHeaders(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 30, 0, time.UTC)
	quota := &countingQuota{limit: 5}
	h := &Handler{
		IPQuota:  quota,
		ClientIP: func(*http.Request) string { return "192.0.2.11" },
		Now:      func() time.Time { return now },
	}
	call := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	h.Clients = ipTestClients{lookupErr: client.ErrNotFound}
	unknown := call("grant_type=client_credentials&client_id=missing")
	quota.seen = map[string]int{}
	h.Clients = ipTestClients{
		app:   client.Application{ID: lifeClientID, Type: client.TypeWeb},
		creds: client.Credentials{Hash: client.Hash(lifeSecret)},
	}
	wrong := call("grant_type=client_credentials&client_id=" + lifeClientID + "&client_secret=bad-secret")
	if unknown.Code != wrong.Code || unknown.Body.String() != wrong.Body.String() {
		t.Fatalf("unknown client and wrong secret differ: unknown %d %s; wrong %d %s",
			unknown.Code, unknown.Body.String(), wrong.Code, wrong.Body.String())
	}
	for _, header := range []string{"WWW-Authenticate", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset", "Retry-After"} {
		if unknown.Header().Get(header) != wrong.Header().Get(header) {
			t.Errorf("%s differs: unknown %q, wrong %q", header, unknown.Header().Get(header), wrong.Header().Get(header))
		}
	}
}

func TestNonAuthenticationClientRefusalDoesNotSpendIPQuota(t *testing.T) {
	quota := &countingQuota{limit: 1}
	h := &Handler{
		Clients: ipTestClients{
			app:   client.Application{ID: lifeClientID, Type: client.TypeSAML},
			creds: client.Credentials{Hash: client.Hash(lifeSecret)},
		},
		IPQuota:  quota,
		ClientIP: func(*http.Request) string { return "192.0.2.14" },
	}
	r := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(
		"grant_type=client_credentials&client_id="+lifeClientID+"&client_secret="+lifeSecret))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest || len(quota.seen) != 0 {
		t.Fatalf("non-authentication refusal = %d, IP quota calls %v", w.Code, quota.seen)
	}
}

func TestCredentialStoreFailureDoesNotSpendIPQuota(t *testing.T) {
	quota := &countingQuota{limit: 1}
	h := &Handler{
		Clients: ipTestClients{
			app:     client.Application{ID: lifeClientID, Type: client.TypeWeb},
			credErr: errors.New("database unavailable"),
		},
		IPQuota:  quota,
		ClientIP: func(*http.Request) string { return "192.0.2.12" },
	}
	r := httptest.NewRequest(http.MethodPost, "/oauth/token",
		strings.NewReader("grant_type=client_credentials&client_id="+lifeClientID+"&client_secret=secret"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError || len(quota.seen) != 0 {
		t.Fatalf("store failure = %d, IP quota calls %v", w.Code, quota.seen)
	}
}

func TestPerIPTokenIs600PerMinute(t *testing.T) {
	if ratelimit.PerIPToken != (ratelimit.Quota{Limit: 600, Window: time.Minute}) {
		t.Fatalf("PerIPToken = %#v", ratelimit.PerIPToken)
	}
}
