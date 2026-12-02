//go:build integration

package login

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/session"
	"github.com/zed378/zed-auth/backend/internal/social"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

const linkSettingsURL = "https://console.example.test/account"

type subjectProviderFake struct {
	provider social.Provider
	subject  string
}

func (p *subjectProviderFake) AuthorizeURL(state, nonce, challenge string) (string, error) {
	return "https://provider.example/authorize?state=" + state, nil
}

func (p *subjectProviderFake) Exchange(context.Context, string, string, string) (social.ProviderIdentity, error) {
	return social.ProviderIdentity{Provider: p.provider, Subject: p.subject}, nil
}

func (s *stack) enableLinkSocial(t *testing.T, provider social.Provider, subject string) *social.LinkStartStore {
	t.Helper()
	s.factory.Exec(
		`UPDATE organizations SET settings = jsonb_set(settings, '{allowed_login_methods}', $2::jsonb) WHERE id=$1`,
		s.orgID, `["password","`+string(provider)+`"]`)
	starts := social.NewLinkStartStore(s.rdb)
	s.login.Social = &SocialFlow{
		Issuer:             "https://auth.example.test",
		AccountSettingsURL: linkSettingsURL,
		Providers: map[social.Provider]SocialProvider{
			provider: &subjectProviderFake{provider: provider, subject: subject},
		},
		States:     social.NewStateStore(s.rdb),
		LinkStarts: starts,
		Identities: social.NewStore(),
	}
	return starts
}

func (s *stack) startLinkAsSession(
	t *testing.T, starts *social.LinkStartStore, provider social.Provider, sessCookie *http.Cookie, sess session.Session,
) (*http.Cookie, string) {
	t.Helper()
	token, err := starts.Issue(context.Background(), social.LinkStart{
		UserID:    sess.UserID,
		OrgID:     sess.OrgID,
		SessionID: sess.ID,
		Provider:  provider,
	})
	if err != nil {
		t.Fatalf("issuing start handle: %v", err)
	}
	r := httptest.NewRequest(http.MethodGet, SocialPath+string(provider)+"/link?request="+url.QueryEscape(token), nil)
	r.AddCookie(sessCookie)
	w := httptest.NewRecorder()
	s.login.SocialLogin(w, r)
	if w.Code != http.StatusFound {
		t.Fatalf("link start status=%d body=%s", w.Code, w.Body.String())
	}
	loc, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == socialCookieName(provider) {
			return c, loc.Query().Get("state")
		}
	}
	t.Fatalf("missing link binding cookie on redirect to %s", loc)
	return nil, ""
}

func (s *stack) linkCallback(provider social.Provider, sessCookie, linkCookie *http.Cookie, query string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, SocialPath+string(provider)+"/callback?"+query, nil)
	if sessCookie != nil {
		r.AddCookie(sessCookie)
	}
	if linkCookie != nil {
		r.AddCookie(linkCookie)
	}
	w := httptest.NewRecorder()
	s.login.SocialLogin(w, r)
	return w
}

func (s *stack) sessionFor(t *testing.T, orgID, userID string) (*http.Cookie, session.Session) {
	t.Helper()
	var (
		created session.Session
		tok     session.Token
	)
	if err := s.db.WithTenant(context.Background(), orgID, func(tx *postgres.Tx) error {
		var err error
		created, tok, err = s.sessions.Create(context.Background(), tx, session.New{
			UserID: userID, OrgID: orgID, AuthMethods: []string{"pwd"},
		}, session.DefaultPolicy, time.Now())
		return err
	}); err != nil {
		t.Fatalf("creating session: %v", err)
	}
	return session.Cookie(tok), created
}

func TestSocialLinkEndToEndAndIdempotentWithPostgresAndRedis(t *testing.T) {
	for _, provider := range []social.Provider{social.Google, social.Microsoft, social.GitHub} {
		t.Run(string(provider), func(t *testing.T) {
			s := setup(t)
			starts := s.enableLinkSocial(t, provider, "stable-subject")
			sessCookie, sess := s.sessionFor(t, s.orgID, s.userID)

			linkCookie, state := s.startLinkAsSession(t, starts, provider, sessCookie, sess)
			w := s.linkCallback(provider, sessCookie, linkCookie, url.Values{"state": {state}, "code": {"private-code"}}.Encode())
			if w.Code != http.StatusFound || !strings.Contains(w.Header().Get("Location"), "social_link=success") {
				t.Fatalf("callback failed: %d loc=%q", w.Code, w.Header().Get("Location"))
			}

			// Verify row persisted and audit event recorded with no subject/code/state.
			var identityID string
			s.factory.QueryRow(&identityID,
				`SELECT id FROM user_identities WHERE user_id = $1 AND provider = $2`,
				s.userID, string(provider))
			if identityID == "" {
				t.Fatal("identity row missing")
			}

			var auditPayload []byte
			s.factory.QueryRow(&auditPayload,
				`SELECT payload FROM events WHERE event_type = 'user.identity.linked' AND actor_user_id = $1 ORDER BY created_at DESC LIMIT 1`,
				s.userID)
			var payload map[string]any
			if err := json.Unmarshal(auditPayload, &payload); err != nil {
				t.Fatal(err)
			}
			if payload["identity_id"] != identityID || payload["provider"] != string(provider) {
				t.Fatalf("unexpected audit payload: %s", auditPayload)
			}
			if strings.Contains(string(auditPayload), "stable-subject") || strings.Contains(string(auditPayload), "private-code") || strings.Contains(string(auditPayload), state) {
				t.Fatalf("sensitive value leaked in audit payload: %s", auditPayload)
			}

			// Replay of old state fails closed.
			replay := s.linkCallback(provider, sessCookie, linkCookie, url.Values{"state": {state}, "code": {"private-code"}}.Encode())
			if !strings.Contains(replay.Header().Get("Location"), "social_link=failed") {
				t.Fatalf("replayed callback accepted: %d loc=%q", replay.Code, replay.Header().Get("Location"))
			}

			// Idempotent duplicate link attempt with a fresh link flow succeeds without creating a second row.
			linkCookie2, state2 := s.startLinkAsSession(t, starts, provider, sessCookie, sess)
			dup := s.linkCallback(provider, sessCookie, linkCookie2, url.Values{"state": {state2}, "code": {"private-code"}}.Encode())
			if !strings.Contains(dup.Header().Get("Location"), "social_link=success") {
				t.Fatalf("idempotent duplicate link failed: %d loc=%q", dup.Code, dup.Header().Get("Location"))
			}
			var count int
			s.factory.QueryRow(&count, `SELECT count(*) FROM user_identities WHERE user_id = $1`, s.userID)
			if count != 1 {
				t.Fatalf("duplicate link created %d rows", count)
			}

			// Resulting linked identity can sign in cleanly via SignInIntent.
			pendingID := s.begin(t)
			signInReq := httptest.NewRequest(http.MethodGet, SocialPath+string(provider)+"?request="+pendingID, nil)
			signInStart := httptest.NewRecorder()
			s.login.SocialLogin(signInStart, signInReq)
			signInLoc, _ := url.Parse(signInStart.Header().Get("Location"))
			var signInCookie *http.Cookie
			for _, c := range signInStart.Result().Cookies() {
				if c.Name == socialCookieName(provider) {
					signInCookie = c
				}
			}
			cb := s.socialCallback(provider, signInCookie, signInLoc.Query().Get("state"))
			if cb.Code != http.StatusFound {
				t.Fatalf("sign-in with newly linked identity failed: %d", cb.Code)
			}
			signedSess := s.socialSession(t, cb)
			if signedSess.UserID != s.userID || !slices.Equal(signedSess.AuthMethods, []string{string(provider)}) {
				t.Fatalf("wrong signed-in session: %+v", signedSess)
			}
		})
	}
}

func TestSocialLinkAbuseCasesWithPostgresAndRedis(t *testing.T) {
	t.Run("session revoked mid-redirect fails closed", func(t *testing.T) {
		s := setup(t)
		starts := s.enableLinkSocial(t, social.Google, "revoked-sub")
		sessCookie, sess := s.sessionFor(t, s.orgID, s.userID)
		linkCookie, state := s.startLinkAsSession(t, starts, social.Google, sessCookie, sess)

		s.factory.Exec(`UPDATE sessions SET revoked_at = now() WHERE id = $1`, sess.ID)
		w := s.linkCallback(social.Google, sessCookie, linkCookie, url.Values{"state": {state}, "code": {"c"}}.Encode())
		if !strings.Contains(w.Header().Get("Location"), "social_link=failed") {
			t.Fatalf("revoked session linked: loc=%q", w.Header().Get("Location"))
		}
		var count int
		s.factory.QueryRow(&count, `SELECT count(*) FROM user_identities`)
		if count != 0 {
			t.Fatal("identity created after session revocation")
		}
	})

	t.Run("cross-tenant conflict returns conflict without disclosing owner", func(t *testing.T) {
		s := setup(t)
		starts := s.enableLinkSocial(t, social.Google, "shared-sub")
		otherOrg := s.factory.Organization(s.factory.Instance())
		otherUser := s.factory.User(otherOrg, "victim-owner@example.test")
		s.factory.Exec(`INSERT INTO user_identities (user_id, provider, provider_subject) VALUES ($1, 'google', 'shared-sub')`, otherUser)

		sessCookie, sess := s.sessionFor(t, s.orgID, s.userID)
		linkCookie, state := s.startLinkAsSession(t, starts, social.Google, sessCookie, sess)

		w := s.linkCallback(social.Google, sessCookie, linkCookie, url.Values{"state": {state}, "code": {"c"}}.Encode())
		loc := w.Header().Get("Location")
		if !strings.Contains(loc, "social_link=conflict") {
			t.Fatalf("expected conflict redirect, got %q", loc)
		}
		if strings.Contains(loc, otherOrg) || strings.Contains(loc, otherUser) || strings.Contains(w.Body.String(), otherUser) {
			t.Fatal("conflict disclosed cross-tenant owner")
		}
	})

	t.Run("matching email never auto-links another account", func(t *testing.T) {
		s := setup(t)
		// Create userB with the email address an attacker might hold at Google.
		userB := s.factory.User(s.orgID, "target-email@example.test")
		starts := s.enableLinkSocial(t, social.Google, "attacker-sub")
		sessCookie, sess := s.sessionFor(t, s.orgID, s.userID)
		linkCookie, state := s.startLinkAsSession(t, starts, social.Google, sessCookie, sess)

		w := s.linkCallback(social.Google, sessCookie, linkCookie, url.Values{"state": {state}, "code": {"c"}}.Encode())
		if !strings.Contains(w.Header().Get("Location"), "social_link=success") {
			t.Fatalf("unexpected callback redirect: %q", w.Header().Get("Location"))
		}
		var ownerID string
		s.factory.QueryRow(&ownerID, `SELECT user_id FROM user_identities WHERE provider = 'google' AND provider_subject = 'attacker-sub'`)
		if ownerID != s.userID || ownerID == userB {
			t.Fatalf("identity bound to %q instead of authenticated caller %q", ownerID, s.userID)
		}
	})

	t.Run("concurrent link race on same subject has exactly one winner", func(t *testing.T) {
		s := setup(t)
		starts := s.enableLinkSocial(t, social.Google, "raced-subject")

		const racers = 8
		type contender struct {
			sessCookie *http.Cookie
			linkCookie *http.Cookie
			state      string
		}
		contenders := make([]contender, racers)
		for i := range racers {
			u := s.factory.User(s.orgID, fmt.Sprintf("racer-%d@example.test", i))
			sc, sess := s.sessionFor(t, s.orgID, u)
			lc, st := s.startLinkAsSession(t, starts, social.Google, sc, sess)
			contenders[i] = contender{sessCookie: sc, linkCookie: lc, state: st}
		}

		start := make(chan struct{})
		results := make(chan string, racers)
		var wg sync.WaitGroup
		for _, c := range contenders {
			wg.Go(func() {
				<-start
				w := s.linkCallback(social.Google, c.sessCookie, c.linkCookie, url.Values{"state": {c.state}, "code": {"c"}}.Encode())
				results <- w.Header().Get("Location")
			})
		}
		close(start)
		wg.Wait()
		close(results)

		successes, conflicts := 0, 0
		for loc := range results {
			switch {
			case strings.Contains(loc, "social_link=success"):
				successes++
			case strings.Contains(loc, "social_link=conflict"):
				conflicts++
			default:
				t.Fatalf("unexpected concurrent outcome: %q", loc)
			}
		}
		if successes != 1 || conflicts != racers-1 {
			t.Fatalf("successes=%d conflicts=%d, want 1 and %d", successes, conflicts, racers-1)
		}
	})
}
