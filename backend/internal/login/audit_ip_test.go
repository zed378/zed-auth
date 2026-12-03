package login

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/httpserver"
	"github.com/zed378/zed-auth/backend/internal/session"
)

// Removing IP from any production audit literal must fail this guard.
func TestAuditEventsHaveClientIP(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			typ, ok := lit.Type.(*ast.SelectorExpr)
			if !ok || typ.Sel.Name != "Event" {
				return true
			}
			pkg, ok := typ.X.(*ast.Ident)
			if !ok || pkg.Name != "audit" {
				return true
			}
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := kv.Key.(*ast.Ident)
				if ok && key.Name == "IP" {
					return true
				}
			}
			t.Errorf("%s: audit.Event lacks IP; supply the trusted client address or document a requestless exception", fset.Position(lit.Pos()))
			return true
		})
	}
}

// These fail if an event drops its IP, truncates IPv6 to /64, or trusts a
// forged forwarding header from a peer outside the configured proxy range.
func TestHostedAuditClientIP(t *testing.T) {
	for _, tc := range []struct{ name, peer, header, want string }{
		{"trusted IPv6", "172.18.0.1:1234", "2001:db8:1:2::abcd", "2001:db8:1:2::abcd"},
		{"untrusted spoof", "192.0.2.45:1234", "203.0.113.99", "192.0.2.45"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolver, bad := httpserver.NewClientIP("CF-Connecting-IP", []string{"172.18.0.1/32"})
			if len(bad) != 0 {
				t.Fatal(bad)
			}
			request := func(path string) *http.Request {
				r := httptest.NewRequest(http.MethodGet, path, nil)
				r.RemoteAddr = tc.peer
				r.Header.Set("CF-Connecting-IP", tc.header)
				return r
			}
			check := func(events []audit.Event, kind string) {
				t.Helper()
				for _, event := range events {
					if string(event.Type) == kind {
						if event.IP != tc.want {
							t.Fatalf("%s IP = %q, want %q", kind, event.IP, tc.want)
						}
						return
					}
				}
				t.Fatalf("missing %s event", kind)
			}
			f, _ := challenged(t)
			f.handler.IP = resolver
			f.handler.authenticate(request("/login"), f.auth.pending, "person@example.test", "password")
			check(f.auditor.events, string(audit.EventMFAChallenged))

			e, _, _ := mandated(t, time.Now().Add(-authn.MFAGracePeriod-time.Hour))
			e.handler.IP = resolver
			e.handler.authenticate(request("/login"), e.auth.pending, "person@example.test", "password")
			check(e.auditor.events, string(audit.EventMFAEnrolmentForced))
			e.handler.auditEnrolled(request(EnrolPath), EnrolState{OrgID: testOrgID, UserID: testUserID})
			check(e.auditor.events, string(audit.EventMFAEnrolled))

			l := newLogoutFixture(t)
			l.handler.IP = resolver
			r := request(LogoutPath + "?" + url.Values{"id_token_hint": {"signed-token"}}.Encode())
			r.AddCookie(&http.Cookie{Name: session.CookieName, Value: strings.Repeat("a", 43)})
			l.handler.ServeHTTP(httptest.NewRecorder(), r)
			check(l.auditor.events, string(audit.EventLogout))
		})
	}
}
