package authorize

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestPF42ProtocolErrorRecoveryAndIsolation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		clients fakeClients
		mutate  func(url.Values)
	}{
		{"unknown", fakeClients{err: errors.New("private database failure")}, func(q url.Values) { q.Set("client_id", "private-client") }},
		{"unregistered", fakeClients{app: webApp()}, func(q url.Values) { q.Set("redirect_uri", "https://attacker.example/private") }},
		{"missing", fakeClients{app: webApp()}, func(q url.Values) { q.Del("redirect_uri") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := validQuery()
			tc.mutate(q)
			q.Set("state", "<script>private-state</script>")
			w := do(handler(t, tc.clients, fakeSessions{}, nil), q, "")
			body := w.Body.String()
			if w.Code != 400 || w.Header().Get("Location") != "" {
				t.Fatal("unvalidated request left local error page")
			}
			for _, want := range []string{"For application developers", "client_id", "redirect_uri", "exactly matches"} {
				if !strings.Contains(body, want) {
					t.Errorf("missing recovery guidance: %s", want)
				}
			}
			for _, secret := range []string{"private-client", "attacker.example", "private-state", "private database failure", testRedirect, testOrgID} {
				if strings.Contains(body, secret) {
					t.Errorf("discloses request or configuration: %s", secret)
				}
			}
			for key, want := range map[string]string{"Referrer-Policy": "no-referrer", "X-Frame-Options": "DENY", "X-Content-Type-Options": "nosniff", "Cache-Control": "no-store"} {
				if w.Header().Get(key) != want {
					t.Errorf("missing header: %s", key)
				}
			}
			csp := w.Header().Get("Content-Security-Policy")
			for _, want := range []string{"default-src 'none'", "frame-ancestors 'none'", "base-uri 'none'", "form-action 'none'", "style-src 'sha256-"} {
				if !strings.Contains(csp, want) {
					t.Errorf("missing CSP restriction: %s", want)
				}
			}
		})
	}
}
