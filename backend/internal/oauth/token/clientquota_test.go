package token

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/oauth/client"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
)

type countingQuota struct {
	limit int
	seen  map[string]int
}

func (q *countingQuota) Consume(_ context.Context, id string, now time.Time) ratelimit.Verdict {
	if q.seen == nil {
		q.seen = map[string]int{}
	}
	q.seen[id]++
	return ratelimit.Quota{Limit: q.limit, Window: time.Minute}.Decide(q.seen[id], now)
}

func TestSpendingAClientQuota(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 59, 500_000_000, time.UTC)
	confidential := client.Application{ID: lifeClientID, Type: client.TypeAPI}
	quota := &countingQuota{limit: 1}

	first := httptest.NewRecorder()
	if err := spendClientQuota(context.Background(), first, quota, confidential, now); err != nil {
		t.Fatalf("first request refused: %v", err)
	}
	if first.Header().Get("X-RateLimit-Limit") != "1" || first.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("headers on an allowed request: %v", first.Header())
	}

	second := httptest.NewRecorder()
	err := spendClientQuota(context.Background(), second, quota, confidential, now)
	oe, ok := err.(Error)
	if !ok || oe.Status != http.StatusTooManyRequests || oe.Code != ErrTemporarilyUnavailable {
		t.Fatalf("second request: %#v", err)
	}
	// Half a second remains in the window; zero would invite an immediate retry.
	if got := second.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q", got)
	}
}

func TestAPublicClientIsNeverCounted(t *testing.T) {
	quota := &countingQuota{limit: 0}
	for _, kind := range []client.Type{client.TypeSPA, client.TypeNative} {
		w := httptest.NewRecorder()
		app := client.Application{ID: lifeClientID, Type: kind}
		if err := spendClientQuota(context.Background(), w, quota, app, time.Now()); err != nil {
			t.Fatalf("%s refused: %v", kind, err)
		}
		if w.Header().Get("X-RateLimit-Limit") != "" {
			t.Fatalf("%s was given a limit header", kind)
		}
	}
	if len(quota.seen) != 0 {
		t.Fatalf("public clients were counted: %v", quota.seen)
	}
}

func TestTheProtocolBounds(t *testing.T) {
	for name, got := range map[string]struct{ have, want int }{
		"token":      {ratelimit.PerClientToken.Limit, 600},
		"revoke":     {ratelimit.PerClientRevoke.Limit, 600},
		"introspect": {ratelimit.PerClientIntrospect.Limit, 6000},
	} {
		if got.have != got.want {
			t.Errorf("%s bound = %d, want %d", name, got.have, got.want)
		}
	}
}

func TestAWrongSecretCannotSpendAClientsAllowance(t *testing.T) {
	f := newLifeFixture(t)
	quota := &countingQuota{limit: 1}
	f.handler.IntrospectQuota, f.handler.RevokeQuota = quota, quota

	for _, target := range []string{"/oauth/introspect", "/oauth/revoke"} {
		form := token("anything")
		form.Set("client_id", lifeClientID)
		form.Set("client_secret", "not-the-secret")
		if w := f.call(t, target, form, false); w.Code != http.StatusUnauthorized {
			t.Fatalf("%s = %d, want 401", target, w.Code)
		}
	}
	if len(quota.seen) != 0 {
		t.Fatalf("unauthenticated requests were counted: %v", quota.seen)
	}
}

func TestIntrospectionAndRevocationHaveSeparateBounds(t *testing.T) {
	f := newLifeFixture(t)
	introspect, revoke := &countingQuota{limit: 1}, &countingQuota{limit: 1}
	f.handler.IntrospectQuota, f.handler.RevokeQuota = introspect, revoke

	if w := f.introspect(t, token("anything")); w.Code != http.StatusOK {
		t.Fatalf("first introspection = %d", w.Code)
	}
	w := f.introspect(t, token("anything"))
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("second introspection = %d, Retry-After %q", w.Code, w.Header().Get("Retry-After"))
	}
	// A refusal must say nothing about the token.
	if body := w.Body.String(); !strings.Contains(body, ErrTemporarilyUnavailable) || strings.Contains(body, "active") {
		t.Fatalf("refusal body: %s", body)
	}
	if w := f.call(t, "/oauth/revoke", token("anything"), true); w.Code != http.StatusOK {
		t.Fatalf("revocation after introspection ran out = %d", w.Code)
	}
	if w := f.call(t, "/oauth/revoke", token("anything"), true); w.Code != http.StatusTooManyRequests {
		t.Fatalf("second revocation = %d, want 429", w.Code)
	}
}
