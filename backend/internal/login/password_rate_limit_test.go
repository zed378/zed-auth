package login

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/mail"
	"github.com/zed378/zed-auth/backend/internal/oauth/authorize"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
	"github.com/zed378/zed-auth/backend/internal/session"
)

type fixedTestIP struct{ address string }

func (ip *fixedTestIP) Of(*http.Request) string { return ip.address }

type forgotQuotaMemory struct {
	quota  ratelimit.Quota
	counts map[string]int
	keys   []string
}

func (q *forgotQuotaMemory) Consume(_ context.Context, key string, now time.Time) ratelimit.Verdict {
	if key == "" {
		return q.quota.Unlimited(now)
	}
	q.keys = append(q.keys, key)
	q.counts[key]++
	return q.quota.Decide(q.counts[key], now)
}

type forgotAuthorization struct{ peeks int }

func (a *forgotAuthorization) Peek(context.Context, string) (authorize.Pending, error) {
	a.peeks++
	return authorize.Pending{}, errors.New("unknown request")
}
func (*forgotAuthorization) Resume(http.ResponseWriter, *http.Request, string, session.Session) {}

type forgotMailer struct{ sent int }

func (m *forgotMailer) Send(context.Context, mail.Message) error {
	m.sent++
	return nil
}

func TestForgotQuotaCountsCSRFPostsPerIPv6NetworkAndStopsIssuance(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	ip := &fixedTestIP{}
	quota := &forgotQuotaMemory{
		quota:  ratelimit.Quota{Limit: 30, Window: time.Hour},
		counts: map[string]int{},
	}
	auth := &forgotAuthorization{}
	mailer := &forgotMailer{}
	f.handler.IP = ip
	f.handler.Now = func() time.Time { return now }
	f.handler.Authorization = auth
	f.handler.Password = &PasswordFlow{Quota: quota, Mailer: mailer}

	get := httptest.NewRecorder()
	f.handler.Forgot(get, httptest.NewRequest(http.MethodGet, ForgotPath+"?request=test-request", nil))
	if len(quota.keys) != 0 {
		t.Fatal("GET spent the POST quota")
	}
	var csrf string
	for _, cookie := range get.Result().Cookies() {
		if cookie.Name == CSRFCookieName {
			csrf = cookie.Value
		}
	}
	if csrf == "" {
		t.Fatal("GET did not issue a CSRF cookie")
	}

	post := func(address, email, token string) *httptest.ResponseRecorder {
		t.Helper()
		ip.address = address
		form := url.Values{"csrf_token": {token}, "request": {"test-request"}, "email": {email}}
		r := httptest.NewRequest(http.MethodPost, ForgotPath, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: csrf})
		w := httptest.NewRecorder()
		f.handler.Forgot(w, r)
		return w
	}

	first := "2001:db8:1:2::1"
	invalid := post(first, "known@example.test", "invalid")
	if invalid.Code != http.StatusOK || len(quota.keys) != 0 {
		t.Fatal("a POST that failed CSRF was counted")
	}

	second := "2001:db8:1:2::abcd"
	for i := 0; i < 30; i++ {
		email := "unknown@example.test"
		if i%2 == 0 {
			email = "known@example.test"
		}
		if w := post(first, email, csrf); w.Code != http.StatusOK {
			t.Fatalf("request %d answered %d, want 200", i+1, w.Code)
		}
	}

	known := post(second, "known@example.test", csrf)
	unknown := post(second, "unknown@example.test", csrf)
	if known.Code != http.StatusTooManyRequests || unknown.Code != known.Code {
		t.Fatalf("over-limit statuses = %d and %d, want identical 429 responses (quota calls %d, reset lookups %d)", known.Code, unknown.Code, len(quota.keys), auth.peeks)
	}
	if len(quota.keys) != 32 {
		t.Fatalf("quota counted %d valid POSTs, want all 32", len(quota.keys))
	}
	if known.Body.String() != unknown.Body.String() {
		t.Fatalf("the over-limit page differs by email:\nknown: %s\nunknown: %s", known.Body.String(), unknown.Body.String())
	}
	if known.Header().Get("Retry-After") == "" || !strings.Contains(strings.ToLower(known.Body.String()), "wait") {
		t.Fatal("the refusal omitted Retry-After or a wait message")
	}
	if auth.peeks != 30 {
		t.Fatalf("reset lookup ran %d times, want 30; refused POST reached issuance", auth.peeks)
	}
	if mailer.sent != 0 {
		t.Fatalf("sent %d reset messages, want none", mailer.sent)
	}
	if got := quota.keys[30]; got != "2001:db8:1:2::/64" {
		t.Fatalf("the second address used quota key %q, want shared /64", got)
	}

	neighbor := post("2001:db8:1:3::1", "unknown@example.test", csrf)
	if neighbor.Code != http.StatusOK {
		t.Fatalf("a neighboring /64 answered %d, want 200", neighbor.Code)
	}
}
