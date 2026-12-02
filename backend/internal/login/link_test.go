package login

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/observability"
	"github.com/zed378/zed-auth/backend/internal/session"
	"github.com/zed378/zed-auth/backend/internal/social"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

const testSettingsURL = "https://console.example.test/account"

// A session cookie has to look like a real token or it is ignored before any lookup.
var testSessionCookie = strings.Repeat("s", 43)

type fakeLinkStarts struct {
	start social.LinkStart
	err   error
	calls int
}

func (f *fakeLinkStarts) Consume(_ context.Context, _ string, provider social.Provider, userID, orgID, sessionID string) (social.LinkStart, error) {
	f.calls++
	if f.err != nil {
		return social.LinkStart{}, f.err
	}
	if f.start.Provider != provider || f.start.UserID != userID || f.start.OrgID != orgID || f.start.SessionID != sessionID {
		return social.LinkStart{}, social.ErrInvalidState
	}
	return f.start, nil
}

type failingAudit struct {
	err error
}

func (f failingAudit) Write(context.Context, *postgres.Tx, audit.Event) error {
	return f.err
}

func socialLinkFixture(t *testing.T, provider social.Provider) (*fixture, *socialProviderFake, *socialStateFake, *socialIdentityFake, *fakeLinkStarts) {
	t.Helper()
	f, p, s, identities := socialFixture(t, provider)
	const sessionID = "33333333-3333-4333-8333-333333333333"
	f.sessions.hasCurrent = true
	f.sessions.current = session.Session{
		ID:     sessionID,
		UserID: testUserID,
		OrgID:  testOrgID,
	}
	identities.linkCreated = true
	starts := &fakeLinkStarts{
		start: social.LinkStart{
			UserID:    testUserID,
			OrgID:     testOrgID,
			SessionID: sessionID,
			Provider:  provider,
		},
	}
	f.handler.Social.AccountSettingsURL = testSettingsURL
	f.handler.Social.LinkStarts = starts
	// The fake database has no transaction; the real row lock is covered by the integration test.
	f.handler.Social.LockSession = func(context.Context, *postgres.Tx, session.Session, time.Time) error { return nil }
	return f, p, s, identities, starts
}

func startHostedLink(t *testing.T, f *fixture, provider social.Provider) (*http.Cookie, *httptest.ResponseRecorder) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, SocialPath+string(provider)+"/link?request=start-handle", nil)
	r.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
	w := httptest.NewRecorder()
	f.handler.SocialLogin(w, r)
	for _, c := range w.Result().Cookies() {
		if c.Name == socialCookieName(provider) {
			return c, w
		}
	}
	return nil, w
}

func assertLinkRedirect(t *testing.T, w *httptest.ResponseRecorder, wantProvider social.Provider, wantResult string) {
	t.Helper()
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302 (body=%s)", w.Code, w.Body.String())
	}
	loc, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatalf("invalid redirect Location %q: %v", w.Header().Get("Location"), err)
	}
	if !strings.HasPrefix(w.Header().Get("Location"), testSettingsURL) {
		t.Fatalf("redirected outside fixed destination: %q", w.Header().Get("Location"))
	}
	if got := loc.Query().Get("social_link"); got != wantResult {
		t.Fatalf("social_link = %q, want %q (location=%q)", got, wantResult, loc.String())
	}
	if wantProvider.Valid() && loc.Query().Get("provider") != string(wantProvider) {
		t.Fatalf("provider = %q, want %q", loc.Query().Get("provider"), wantProvider)
	}
}

func TestSocialHostedLinkSuccessAndAudit(t *testing.T) {
	for _, provider := range []social.Provider{social.Google, social.Microsoft, social.GitHub} {
		t.Run(string(provider), func(t *testing.T) {
			f, p, s, identities, _ := socialLinkFixture(t, provider)
			var logBuf bytes.Buffer
			f.handler.Log = observability.NewLogger(&logBuf, observability.Options{Level: "debug", Format: "json"})

			cookie, startResp := startHostedLink(t, f, provider)
			if cookie == nil || startResp.Code != http.StatusFound {
				t.Fatalf("start failed: code=%d cookie=%v", startResp.Code, cookie)
			}
			if !strings.HasPrefix(cookie.Value, "link:") || !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
				t.Fatalf("unsafe or malformed link cookie: %+v", cookie)
			}
			if s.binding.Intent != social.LinkIntent || s.binding.UserID != testUserID || s.binding.SessionID != f.sessions.current.ID {
				t.Fatalf("state binding missing link context: %+v", s.binding)
			}

			r := httptest.NewRequest(http.MethodGet, SocialPath+string(provider)+"/callback?state=opaque&code=secret-auth-code", nil)
			r.AddCookie(cookie)
			r.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
			w := httptest.NewRecorder()
			f.handler.SocialLogin(w, r)

			assertLinkRedirect(t, w, provider, "success")
			if p.calls != 1 || identities.linkCalls != 1 {
				t.Fatalf("exchange=%d link=%d", p.calls, identities.linkCalls)
			}
			if identities.lastLink.userID != testUserID || identities.lastLink.provider != provider || identities.lastLink.subject != "stable-subject" {
				t.Fatalf("linked wrong target: %+v", identities.lastLink)
			}
			if len(f.auditor.events) != 1 || f.auditor.events[0].Type != audit.EventIdentityLinked {
				t.Fatalf("expected one user.identity.linked audit event, got %+v", f.auditor.events)
			}
			ev := f.auditor.events[0]
			if ev.ActorUserID != testUserID || ev.OrgID != testOrgID || ev.Payload["provider"] != string(provider) || ev.Payload["identity_id"] == "" {
				t.Fatalf("incomplete audit payload: %+v", ev)
			}
			for _, sensitive := range []string{"secret-auth-code", "opaque", "stable-subject"} {
				if strings.Contains(w.Header().Get("Location"), sensitive) || strings.Contains(w.Body.String(), sensitive) || strings.Contains(logBuf.String(), sensitive) {
					t.Fatalf("leaked sensitive value %q", sensitive)
				}
			}
		})
	}
}

func TestSocialHostedLinkAbuseAndEdgeCases(t *testing.T) {
	t.Run("login CSRF start session swap rejected", func(t *testing.T) {
		f, p, _, identities, _ := socialLinkFixture(t, social.Google)
		// Browser carries victim's session cookie, not attacker's bound session.
		f.sessions.current.UserID = "99999999-9999-4999-8999-999999999999"
		cookie, w := startHostedLink(t, f, social.Google)
		if cookie != nil {
			t.Fatal("set binding cookie for mismatched start session")
		}
		assertLinkRedirect(t, w, social.Google, "failed")
		if p.calls != 0 || identities.linkCalls != 0 {
			t.Fatal("start mismatch reached provider")
		}
	})

	t.Run("callback session swap, missing cookie, replay, and tampered params rejected", func(t *testing.T) {
		for _, scenario := range []string{
			"missing-session", "wrong-session", "wrong-user", "wrong-org",
			"missing-cookie", "wrong-browser", "wrong-state", "duplicate-state", "replay",
		} {
			t.Run(scenario, func(t *testing.T) {
				f, p, _, identities, _ := socialLinkFixture(t, social.Google)
				cookie, _ := startHostedLink(t, f, social.Google)
				if cookie == nil {
					t.Fatal("missing start cookie")
				}
				query := "state=opaque&code=secret-auth-code&user_id=attacker&org_id=other&redirect_uri=https://evil.example"
				hasSessionCookie := true

				switch scenario {
				case "missing-session":
					hasSessionCookie = false
					f.sessions.hasCurrent = false
				case "wrong-session":
					f.sessions.current.ID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
				case "wrong-user":
					f.sessions.current.UserID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
				case "wrong-org":
					f.sessions.current.OrgID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
				case "missing-cookie":
					cookie = nil
				case "wrong-browser":
					parts := strings.SplitN(cookie.Value, "~", 2)
					cookie.Value = parts[0] + "~" + strings.Repeat("A", 43)
				case "wrong-state":
					query = "state=tampered&code=secret-auth-code"
				case "duplicate-state":
					query = "state=opaque&state=opaque&code=secret-auth-code"
				case "replay":
					r1 := httptest.NewRequest(http.MethodGet, SocialPath+"google/callback?state=opaque&code=secret-auth-code", nil)
					r1.AddCookie(cookie)
					r1.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
					w1 := httptest.NewRecorder()
					f.handler.SocialLogin(w1, r1)
					assertLinkRedirect(t, w1, social.Google, "success")
				}

				r := httptest.NewRequest(http.MethodGet, SocialPath+"google/callback?"+query, nil)
				if cookie != nil {
					r.AddCookie(cookie)
				}
				if hasSessionCookie {
					r.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
				}
				w := httptest.NewRecorder()
				f.handler.SocialLogin(w, r)

				if scenario == "missing-cookie" {
					// Without a link cookie, callback treats as invalid SignInIntent and renders generic error.
					if w.Code == http.StatusFound {
						t.Fatal("missing cookie must not redirect to success")
					}
					return
				}
				if scenario == "duplicate-state" {
					// Repeated parameters are refused before the callback looks at the cookie.
					if w.Code != http.StatusBadRequest || p.calls != 0 || identities.linkCalls != 0 {
						t.Fatalf("duplicate state: status=%d exchange=%d link=%d", w.Code, p.calls, identities.linkCalls)
					}
					return
				}
				assertLinkRedirect(t, w, social.Google, "failed")
				if scenario != "replay" && (p.calls != 0 || identities.linkCalls != 0) {
					t.Fatalf("%s reached provider or link store", scenario)
				}
				if scenario == "replay" && identities.linkCalls != 1 {
					t.Fatalf("replayed state called Link %d times, want 1", identities.linkCalls)
				}
			})
		}
	})

	t.Run("tampered callback parameters redirect only to fixed destination", func(t *testing.T) {
		f, _, _, _, _ := socialLinkFixture(t, social.Google)
		cookie, _ := startHostedLink(t, f, social.Google)
		r := httptest.NewRequest(http.MethodGet,
			SocialPath+"google/callback?state=opaque&code=c&user_id=9999&org_id=8888&redirect_uri=https://attacker.example/steal",
			nil)
		r.AddCookie(cookie)
		r.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
		w := httptest.NewRecorder()
		f.handler.SocialLogin(w, r)
		assertLinkRedirect(t, w, social.Google, "success")
	})

	t.Run("provider consent cancelled returns cancelled without exchanging code", func(t *testing.T) {
		f, p, _, identities, _ := socialLinkFixture(t, social.Google)
		cookie, _ := startHostedLink(t, f, social.Google)
		r := httptest.NewRequest(http.MethodGet, SocialPath+"google/callback?state=opaque&error=access_denied", nil)
		r.AddCookie(cookie)
		r.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
		w := httptest.NewRecorder()
		f.handler.SocialLogin(w, r)
		assertLinkRedirect(t, w, social.Google, "cancelled")
		if p.calls != 0 || identities.linkCalls != 0 || len(f.auditor.events) != 0 {
			t.Fatal("cancelled consent touched provider or identity store")
		}
	})

	t.Run("subject already owned returns conflict without disclosing owner", func(t *testing.T) {
		f, _, _, identities, _ := socialLinkFixture(t, social.Google)
		identities.linkErr = social.ErrIdentityOwned
		cookie, _ := startHostedLink(t, f, social.Google)
		r := httptest.NewRequest(http.MethodGet, SocialPath+"google/callback?state=opaque&code=c", nil)
		r.AddCookie(cookie)
		r.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
		w := httptest.NewRecorder()
		f.handler.SocialLogin(w, r)
		assertLinkRedirect(t, w, social.Google, "conflict")
		if len(f.auditor.events) != 0 {
			t.Fatal("conflict wrote linked audit event")
		}
	})

	t.Run("session revoked or account disabled or policy removed mid-redirect fails closed", func(t *testing.T) {
		for _, tc := range []string{"revoked", "disabled", "policy-removed", "audit-failed"} {
			t.Run(tc, func(t *testing.T) {
				f, _, _, identities, _ := socialLinkFixture(t, social.Google)
				cookie, _ := startHostedLink(t, f, social.Google)
				switch tc {
				case "revoked":
					f.sessions.hasCurrent = false
				case "disabled":
					f.users.user.Status = "deactivated"
				case "policy-removed":
					policy := authn.DefaultLoginPolicy
					policy.AllowedMethods = []string{"password"}
					f.handler.Policies = fakePolicies{login: &policy}
				case "audit-failed":
					f.handler.Audit = failingAudit{err: errors.New("audit unavailable")}
				}
				r := httptest.NewRequest(http.MethodGet, SocialPath+"google/callback?state=opaque&code=c", nil)
				r.AddCookie(cookie)
				r.AddCookie(&http.Cookie{Name: session.CookieName, Value: testSessionCookie})
				w := httptest.NewRecorder()
				f.handler.SocialLogin(w, r)
				assertLinkRedirect(t, w, social.Google, "failed")
				if tc != "audit-failed" && identities.linkCalls != 0 {
					t.Fatalf("%s reached Link()", tc)
				}
			})
		}
	})

	t.Run("unset AccountSettingsURL fails closed", func(t *testing.T) {
		f, _, _, _, _ := socialLinkFixture(t, social.Google)
		f.handler.Social.AccountSettingsURL = ""
		_, w := startHostedLink(t, f, social.Google)
		if w.Code != http.StatusBadRequest || w.Header().Get("Location") != "" {
			t.Fatalf("expected 400 without redirect when URL unset, got %d loc=%q", w.Code, w.Header().Get("Location"))
		}
	})
}
