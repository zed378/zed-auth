package login

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/httpserver"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
)

// perIPLimiter enforces ratelimit.PerIP using ratelimit.IPKey, Evaluate, and
// Next while recording each resolved IP handed to Check and Fail. Per-address
// throttling is intentionally excluded here so tests that vary email per
// request trigger rate limiting solely through the resolved client IP.
type perIPLimiter struct {
	mu      sync.Mutex
	states  map[string]ratelimit.State
	checked []string
	failed  []string
}

func newPerIPLimiter() *perIPLimiter {
	return &perIPLimiter{states: map[string]ratelimit.State{}}
}

func (l *perIPLimiter) Check(_ context.Context, _, ip string, now time.Time) (ratelimit.Decision, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.checked = append(l.checked, ip)
	if ip == "" {
		return ratelimit.Decision{Allowed: true}, ""
	}
	d := ratelimit.Evaluate(l.states[ratelimit.IPKey(ip)], ratelimit.PerIP, now)
	if !d.Allowed {
		return d, "ip"
	}
	return d, ""
}

func (l *perIPLimiter) Fail(_ context.Context, _, ip string, now time.Time) (bool, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.failed = append(l.failed, ip)
	if ip == "" {
		return false, ""
	}
	key := ratelimit.IPKey(ip)
	next := ratelimit.Next(l.states[key], ratelimit.PerIP, now)
	l.states[key] = next
	return !next.Until.IsZero(), "ip"
}

func (l *perIPLimiter) Succeed(context.Context, string) {}

// attemptsBeforeRefusal is Free+1: the failure that exceeds the allowance is
// still checked, and it is the one that starts the cooldown (ratelimit.Next).
var attemptsBeforeRefusal = ratelimit.PerIP.Free + 1

func routedLoginFixture(t *testing.T, header string, cidrs []string) (*fixture, *perIPLimiter, http.Handler) {
	t.Helper()

	f := newFixture(t)
	f.users.user = authn.User{ID: testUserID, OrgID: testOrgID, Status: authn.StatusActive}
	f.users.verified = false

	limiter := newPerIPLimiter()
	f.handler.Limiter = limiter

	resolver, bad := httpserver.NewClientIP(header, cidrs)
	if len(bad) != 0 || !resolver.Configured() {
		t.Fatalf("unexpected client IP setup: bad=%v configured=%v", bad, resolver.Configured())
	}
	f.handler.IP = resolver

	srv := httpserver.New(config.HTTPConfig{Addr: "127.0.0.1:0", WriteTimeout: time.Minute}, httpserver.Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Health: &httpserver.Health{},
		Login:  f.handler,
	})
	return f, limiter, srv.Handler()
}

func postLoginViaRouter(
	router http.Handler, peer string, sendHeader bool, headerName, headerVal, email string,
) *httptest.ResponseRecorder {
	csrf := strings.Repeat("c", csrfLength)
	form := credentials()
	form.Set("request", testPendingID)
	form.Set("email", email)
	form.Set(csrfField, csrf)

	r := httptest.NewRequest(http.MethodPost, Path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.RemoteAddr = peer
	if sendHeader {
		r.Header.Set(headerName, headerVal)
	}
	withCSRF(r, csrf)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w
}

// How this test can fail:
//   - If httpserver or login.Handler trusts CF-Connecting-IP when RemoteAddr is
//     not in TrustedProxyCIDRs, each spoofed header gets a fresh counter,
//     attempt PerIP.Free+2 is not rate-limited, and audit records the spoofed IP.
func TestRouterClientIP_UntrustedPeerHeaderIsIgnored(t *testing.T) {
	const (
		trustedGateway = "172.18.0.1/32"
		untrustedPeer  = "198.51.100.77"
	)
	f, limiter, router := routedLoginFixture(t, "CF-Connecting-IP", []string{trustedGateway})

	for i := 0; i < attemptsBeforeRefusal; i++ {
		w := postLoginViaRouter(
			router,
			fmt.Sprintf("%s:%d", untrustedPeer, 51000+i),
			true,
			"CF-Connecting-IP",
			fmt.Sprintf("203.0.113.%d", i+1),
			fmt.Sprintf("untrusted-%d@example.test", i),
		)
		if strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
			t.Fatalf("attempt %d/%d was rate-limited unexpectedly", i+1, attemptsBeforeRefusal)
		}
		if !strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
			t.Fatalf("attempt %d did not reach credential check:\n%s", i+1, w.Body.String())
		}
	}

	if len(limiter.failed) != attemptsBeforeRefusal {
		t.Fatalf("recorded %d failures, want %d", len(limiter.failed), attemptsBeforeRefusal)
	}
	for i, gotIP := range limiter.failed {
		if gotIP != untrustedPeer {
			t.Fatalf("failure %d used IP %q, want peer %q (header was trusted from untrusted peer)", i, gotIP, untrustedPeer)
		}
	}
	for _, ev := range f.auditor.events {
		if ev.Type == audit.EventLoginFailed && ev.IP != untrustedPeer {
			t.Fatalf("audit recorded spoofed IP %q, want peer %q", ev.IP, untrustedPeer)
		}
	}

	// One more attempt from the same untrusted peer with a brand-new header must
	// hit the peer's rate-limit refusal before credential verification.
	refused := postLoginViaRouter(
		router,
		untrustedPeer+":59999",
		true,
		"CF-Connecting-IP",
		"203.0.113.250",
		"untrusted-final@example.test",
	)
	if !strings.Contains(refused.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
		t.Fatalf("attempt %d from untrusted peer was not rate-limited:\n%s", attemptsBeforeRefusal+1, refused.Body.String())
	}
	if len(limiter.failed) != attemptsBeforeRefusal {
		t.Fatalf("rate-limited request recorded another credential failure (%d total)", len(limiter.failed))
	}
}

// How this test can fail:
//   - If a trusted peer's forwarding header is ignored (or keyed on RemoteAddr),
//     client A either never exceeds PerIP.Free or locking out client A also locks
//     out client B behind the same proxy gateway.
func TestRouterClientIP_TrustedPeerSeparatesCountersByHeader(t *testing.T) {
	const (
		trustedGateway = "172.18.0.1/32"
		clientA        = "203.0.113.10"
		clientB        = "203.0.113.20"
	)
	f, limiter, router := routedLoginFixture(t, "CF-Connecting-IP", []string{trustedGateway})

	for i := 0; i < attemptsBeforeRefusal; i++ {
		w := postLoginViaRouter(
			router,
			fmt.Sprintf("172.18.0.1:%d", 40000+i),
			true,
			"CF-Connecting-IP",
			clientA,
			fmt.Sprintf("client-a-%d@example.test", i),
		)
		if !strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
			t.Fatalf("client A attempt %d/%d did not reach credential check:\n%s", i+1, attemptsBeforeRefusal, w.Body.String())
		}
	}

	// Client A's next attempt through the proxy must be blocked.
	blockedA := postLoginViaRouter(
		router,
		"172.18.0.1:41000",
		true,
		"CF-Connecting-IP",
		clientA,
		"client-a-over@example.test",
	)
	if !strings.Contains(blockedA.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
		t.Fatalf("client A should be rate-limited after %d failures:\n%s", attemptsBeforeRefusal, blockedA.Body.String())
	}

	// Client B arriving through the exact same trusted proxy peer must still have
	// an independent counter and reach credential verification.
	allowedB := postLoginViaRouter(
		router,
		"172.18.0.1:41001",
		true,
		"CF-Connecting-IP",
		clientB,
		"client-b-0@example.test",
	)
	if strings.Contains(allowedB.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
		t.Fatal("client B was locked out by client A's counter through shared proxy")
	}
	if !strings.Contains(allowedB.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
		t.Fatalf("client B did not reach credential check:\n%s", allowedB.Body.String())
	}

	lastFailIP := limiter.failed[len(limiter.failed)-1]
	if lastFailIP != clientB {
		t.Fatalf("last failure IP = %q, want %q", lastFailIP, clientB)
	}
	if len(f.auditor.events) == 0 {
		t.Fatal("expected failed login audit events to be recorded")
	}
	lastAudit := f.auditor.events[len(f.auditor.events)-1]
	if lastAudit.IP != clientB {
		t.Fatalf("last audit IP = %q, want %q", lastAudit.IP, clientB)
	}
}

// How this test can fail:
//   - If ClientIP takes the first element of a comma-separated list or accepts
//     non-IP / host:port values verbatim, malformed headers get distinct buckets
//     instead of falling back to the trusted peer address.
func TestRouterClientIP_CommaListOrJunkFallsBackToPeer(t *testing.T) {
	const (
		trustedPeer = "172.18.0.1"
		cleanClient = "203.0.113.30"
	)
	f, limiter, router := routedLoginFixture(t, "CF-Connecting-IP", []string{trustedPeer + "/32"})

	malformed := []string{
		"203.0.113.10, 198.51.100.2",
		"not-an-ip",
		"203.0.113.10:8080",
		"",
	}

	for i := 0; i < attemptsBeforeRefusal; i++ {
		hdr := malformed[i%len(malformed)]
		w := postLoginViaRouter(
			router,
			fmt.Sprintf("%s:%d", trustedPeer, 42000+i),
			true,
			"CF-Connecting-IP",
			hdr,
			fmt.Sprintf("junk-%d@example.test", i),
		)
		if !strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
			t.Fatalf("attempt %d (header %q) did not reach credential check:\n%s", i+1, hdr, w.Body.String())
		}
	}

	for i, gotIP := range limiter.failed {
		if gotIP != trustedPeer {
			t.Fatalf("failure %d recorded IP %q, want fallback peer %q", i, gotIP, trustedPeer)
		}
	}
	for _, ev := range f.auditor.events {
		if ev.Type == audit.EventLoginFailed && ev.IP != trustedPeer {
			t.Fatalf("audit recorded %q for malformed header, want fallback peer %q", ev.IP, trustedPeer)
		}
	}

	// A subsequent attempt with yet another malformed header hits the shared peer counter.
	refused := postLoginViaRouter(
		router,
		trustedPeer+":42999",
		true,
		"CF-Connecting-IP",
		"999.999.999.999, garbage",
		"junk-final@example.test",
	)
	if !strings.Contains(refused.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
		t.Fatalf("shared fallback peer counter was not exhausted:\n%s", refused.Body.String())
	}

	// Meanwhile a valid single-IP header from the same proxy still has its own counter.
	cleanResp := postLoginViaRouter(
		router,
		trustedPeer+":43000",
		true,
		"CF-Connecting-IP",
		cleanClient,
		"clean-after-junk@example.test",
	)
	if strings.Contains(cleanResp.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
		t.Fatal("valid client IP header was affected by fallback peer exhaustion")
	}
}
