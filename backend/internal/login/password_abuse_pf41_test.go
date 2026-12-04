package login

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/observability"
	"github.com/zed378/zed-auth/backend/internal/user"
	"golang.org/x/net/html"
)

// PF-41, docs/SECURITY/02 sections 6, 12 and 13. These tests exercise the
// hosted HTTP handlers without requiring the database integration build tag.
const pf41Bearer = "PF41privateToken0123456789abcdefghijklmnopqrs"

func pf41Response(t *testing.T, purpose, scenario string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	h := newFixture(t).handler
	var logs bytes.Buffer
	h.Log = observability.NewLogger(&logs, observability.Options{Level: "debug", Format: "json"})
	h.Log.Info("pf41 log capture control")
	lookups := 0
	h.Password = &PasswordFlow{Lookup: func(_ context.Context, token string, _ time.Time) (user.Claim, error) {
		lookups++
		if token != pf41Bearer {
			t.Fatal("handler did not look up the submitted token")
		}
		if strings.HasPrefix(scenario, "lookup-error") {
			return user.Claim{}, errors.New("lookup failed for " + pf41Bearer)
		}
		return user.Claim{OrgID: testOrgID, UserID: testUserID, Purpose: purpose}, nil
	}}
	if scenario == "policy-read-error" || scenario == "submit-error" {
		// Dependencies can include request data in an error. The page boundary
		// must not forward a bearer token into its logger or public error page.
		h.DB = fakeTenant{err: errors.New("dependency failed for " + pf41Bearer)}
	}
	r := httptest.NewRequest(http.MethodGet, "/password/set?token="+pf41Bearer, nil)
	if scenario == "stale-csrf" || scenario == "mismatch" || scenario == "submit-error" || scenario == "lookup-error-post" {
		csrf := strings.Repeat("c", csrfLength)
		form := url.Values{"token": {pf41Bearer}, "csrf_token": {csrf},
			"password": {"A sufficiently long password 123!"}, "password_confirm": {"A sufficiently long password 123!"}}
		if scenario == "mismatch" {
			form.Set("password_confirm", "different")
		}
		r = httptest.NewRequest(http.MethodPost, "/password/set", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if scenario != "stale-csrf" {
			r.AddCookie(csrfCookie(csrf))
		}
	}
	w := httptest.NewRecorder()
	h.SetPassword(w, r)
	if lookups != 1 {
		t.Fatalf("lookup calls = %d, want 1", lookups)
	}
	if !strings.Contains(logs.String(), "pf41 log capture control") {
		t.Fatal("logger capture did not work")
	}
	if (scenario == "policy-read-error" || scenario == "submit-error") && !strings.Contains(logs.String(), `"level":"ERROR"`) {
		t.Fatal("dependency failure did not exercise error logging")
	}
	return w, logs.String()
}

func pf41ContainsToken(value string) bool { return strings.Contains(value, pf41Bearer) }

// Return violations so the SAME assertions can be tested with deliberate leaks.
func pf41PageViolations(w *httptest.ResponseRecorder, logs string, wantForm bool) []string {
	var problems []string
	add := func(s string) { problems = append(problems, s) }
	for name, want := range map[string]string{"Referrer-Policy": "no-referrer", "Cache-Control": "no-store"} {
		if w.Header().Get(name) != want {
			add(name)
		}
	}
	if pf41ContainsToken(logs) {
		add("logs")
	}
	if pf41ContainsToken(fmt.Sprint(w.Header())) {
		add("response headers")
	}
	doc, err := html.Parse(strings.NewReader(w.Body.String()))
	if err != nil {
		return append(problems, "invalid HTML")
	}
	var style strings.Builder
	hiddenTokens, forms, titles := 0, 0, 0
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode || n.Type == html.CommentNode {
			if pf41ContainsToken(n.Data) {
				add("visible or embedded token")
			}
		}
		if n.Type == html.ElementNode {
			attrs := map[string]string{}
			for _, a := range n.Attr {
				attrs[a.Key] = a.Val
			}
			isToken := n.Data == "input" && attrs["name"] == "token" && attrs["type"] == "hidden" && attrs["value"] == pf41Bearer
			if isToken {
				hiddenTokens++
			}
			if n.Data == "form" {
				forms++
				if attrs["action"] != "/password/set" || attrs["method"] != "post" {
					add("form destination")
				}
			}
			if n.Data == "title" {
				titles++
			}
			switch n.Data {
			case "script", "iframe", "object", "embed", "base":
				add("active content")
			case "meta":
				if strings.EqualFold(attrs["http-equiv"], "refresh") {
					add("active content")
				}
			case "style":
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					style.WriteString(c.Data)
				}
			}
			for _, a := range n.Attr {
				if pf41ContainsToken(a.Val) && !(isToken && a.Key == "value") {
					add("token outside hidden field")
				}
				if strings.HasPrefix(a.Key, "on") || a.Key == "style" || a.Key == "srcdoc" {
					add("active content")
				}
				switch a.Key {
				case "src", "href", "action", "formaction", "poster", "data", "background", "ping", "manifest", "srcset":
					// The hosted page needs only local paths. Reject absolute,
					// protocol-relative and encoded authority/scheme references.
					for _, candidate := range strings.Split(a.Val, ",") {
						fields := strings.Fields(candidate)
						if len(fields) == 0 {
							continue
						}
						u, err := url.Parse(fields[0])
						if err != nil || u.IsAbs() || u.Host != "" || strings.Contains(fields[0], `\`) {
							add("external resource")
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if (wantForm && (forms != 1 || hiddenTokens != 1)) || (!wantForm && (forms != 0 || hiddenTokens != 0)) || titles != 1 {
		add("page shape")
	}
	css := strings.ToLower(style.String())
	if strings.Contains(css, "url(") || strings.Contains(css, "@import") || strings.Contains(css, `\`) {
		add("CSS resource")
	}
	formAction := "'none'"
	if wantForm {
		formAction = "'self'"
	}
	digest := sha256.Sum256([]byte(style.String()))
	// Independent expected policy, including the hash of the actual stylesheet:
	// substring checks alone miss permissive sources appended to a directive.
	wantCSP := "default-src 'none'; style-src 'sha256-" + base64.StdEncoding.EncodeToString(digest[:]) +
		"'; img-src 'none'; form-action " + formAction + "; frame-ancestors 'none'; base-uri 'none'"
	if style.Len() == 0 || w.Header().Get("Content-Security-Policy") != wantCSP {
		add("CSP")
	}
	return problems
}

func TestPF41TokenPagesDoNotLeak(t *testing.T) {
	for _, purpose := range []string{user.PurposeInvite, user.PurposeReset} {
		for _, scenario := range []string{"get", "stale-csrf", "mismatch", "lookup-error-get", "lookup-error-post", "policy-read-error", "submit-error"} {
			t.Run(purpose+"/"+scenario, func(t *testing.T) {
				w, logs := pf41Response(t, purpose, scenario)
				wantForm := scenario == "get" || scenario == "stale-csrf" || scenario == "mismatch"
				wantStatus := http.StatusOK
				if scenario == "policy-read-error" {
					wantStatus = http.StatusInternalServerError
				}
				if w.Code != wantStatus {
					t.Fatalf("status = %d, want %d", w.Code, wantStatus)
				}
				if got := pf41PageViolations(w, logs, wantForm); len(got) != 0 {
					t.Fatalf("token safety violations: %v", got)
				}
				if wantForm && !strings.Contains(w.Body.String(), `name="password"`) {
					t.Fatal("password form did not render")
				}
				if scenario == "stale-csrf" && !strings.Contains(w.Body.String(), "That form expired") {
					t.Fatal("stale-CSRF path did not render its error")
				}
				if scenario == "mismatch" && !strings.Contains(w.Body.String(), "Those passwords do not match") {
					t.Fatal("mismatched-password path did not render its error")
				}
			})
		}
	}
}

func pf41SameResponse(a, b *httptest.ResponseRecorder) bool {
	return a.Code == b.Code && reflect.DeepEqual(a.Header(), b.Header()) && a.Body.String() == b.Body.String()
}

func TestPF41InvalidExpiredAndUsedTokensAreIndistinguishable(t *testing.T) {
	for _, purpose := range []string{user.PurposeInvite, user.PurposeReset} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			t.Run(purpose+"/"+method, func(t *testing.T) {
				h := newFixture(t).handler
				now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
				// Model the persisted states at the Lookup seam. The real store
				// folds missing, expired and consumed rows into ErrTokenInvalid.
				states := map[string]struct {
					expires time.Time
					used    bool
				}{"expired": {expires: now.Add(-time.Hour)}, "used": {expires: now.Add(time.Hour), used: true}, "valid": {expires: now.Add(time.Hour)}}
				calls := 0
				h.Password = &PasswordFlow{Lookup: func(_ context.Context, token string, _ time.Time) (user.Claim, error) {
					calls++
					state, exists := states[token]
					if !exists || state.used || !state.expires.After(now) {
						return user.Claim{}, user.ErrTokenInvalid
					}
					return user.Claim{OrgID: testOrgID, UserID: testUserID, Purpose: purpose}, nil
				}}
				var baseline *httptest.ResponseRecorder
				for _, token := range []string{"invalid", "expired", "used"} {
					r := httptest.NewRequest(method, "/password/set?token="+token, nil)
					if method == http.MethodPost {
						csrf := strings.Repeat("c", csrfLength)
						form := url.Values{"token": {token}, "csrf_token": {csrf}, "password": {"same"}, "password_confirm": {"same"}}
						r = httptest.NewRequest(method, "/password/set", strings.NewReader(form.Encode()))
						r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
						r.AddCookie(csrfCookie(csrf))
					}
					w := httptest.NewRecorder()
					h.SetPassword(w, r)
					if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "This link is not valid") || !strings.Contains(w.Body.String(), "Forgot password") {
						t.Fatal("failure did not render the generic recovery page")
					}
					if baseline != nil && !pf41SameResponse(baseline, w) {
						t.Fatal("token state changed the status, headers or body")
					}
					baseline = w
				}
				if calls != 3 {
					t.Fatalf("lookup calls = %d, want 3", calls)
				}
				// A valid token must reach the form, so a handler that refuses
				// every request cannot satisfy the uniformity assertion.
				w := httptest.NewRecorder()
				h.SetPassword(w, httptest.NewRequest(http.MethodGet, "/password/set?token=valid", nil))
				if !strings.Contains(w.Body.String(), `name="password"`) || pf41SameResponse(baseline, w) {
					t.Fatal("valid-token control did not reach the form")
				}
				for _, field := range []string{"status", "headers", "body"} {
					changed := httptest.NewRecorder()
					changed.Code = baseline.Code
					changed.HeaderMap = baseline.Header().Clone()
					changed.Body.WriteString(baseline.Body.String())
					if field == "status" {
						changed.Code++
					}
					if field == "headers" {
						changed.Header().Set("X-Token-State", "used")
					}
					if field == "body" {
						changed.Body.WriteString("expired")
					}
					if pf41SameResponse(baseline, changed) {
						t.Fatalf("uniformity assertion missed changed %s", field)
					}
				}
			})
		}
	}
}

func TestPF41SafetyAssertionsCatchDeliberateLeaks(t *testing.T) {
	baseline, _ := pf41Response(t, user.PurposeInvite, "get")
	if got := pf41PageViolations(baseline, "", true); len(got) != 0 {
		t.Fatalf("safe control rejected: %v", got)
	}
	for _, tc := range []struct{ name, want, fragment string }{
		{"title", "visible or embedded token", "<title>" + pf41Bearer + "</title>"},
		{"error", "visible or embedded token", "<div role=alert>" + pf41Bearer + "</div>"},
		{"analytics", "token outside hidden field", `<div data-analytics="` + pf41Bearer + `"></div>`},
		{"script", "active content", `<script src="https://third-party.example/analytics.js"></script>`},
		{"image", "external resource", `<img src="//third-party.example/pixel">`},
		{"stylesheet", "external resource", `<link rel=stylesheet href="https://third-party.example/font.css">`},
		{"srcset", "external resource", `<img srcset="/local.png 1x, https://third-party.example/pixel 2x">`},
		{"CSS", "CSS resource", `<style>@import 'https://third-party.example/font.css';</style>`},
		{"inline script", "active content", `<button onclick="steal()">Click</button>`},
		{"referrer", "Referrer-Policy", ""},
		{"cache", "Cache-Control", ""},
		{"CSP removed", "CSP", ""},
		{"CSP weakened", "CSP", ""},
		{"logs", "logs", ""},
		{"redirect", "response headers", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			w.HeaderMap = baseline.Header().Clone()
			w.Body.WriteString(baseline.Body.String() + tc.fragment)
			logs := ""
			switch tc.name {
			case "referrer":
				w.Header().Set("Referrer-Policy", "unsafe-url")
			case "cache":
				w.Header().Del("Cache-Control")
			case "CSP removed":
				w.Header().Del("Content-Security-Policy")
			case "CSP weakened":
				w.Header().Set("Content-Security-Policy", baseline.Header().Get("Content-Security-Policy")+"; script-src 'unsafe-inline' https:")
			case "logs":
				logs = "lookup error: " + pf41Bearer
			case "redirect":
				w.Header().Set("Location", "/login?token="+pf41Bearer)
			}
			if !strings.Contains(strings.Join(pf41PageViolations(w, logs, true), "\n"), tc.want) {
				t.Fatalf("assertion missed deliberate %s leak", tc.name)
			}
		})
	}
}
