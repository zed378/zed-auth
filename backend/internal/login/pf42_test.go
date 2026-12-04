package login

import (
	"net/url"
	"strings"
	"testing"
)

func TestPF42LogoutReportsActualScope(t *testing.T) {
	for _, tc := range []struct {
		name   string
		form   url.Values
		cookie bool
		want   string
		absent string
	}{
		{"current", url.Values{}, true, "This browser session has ended.", "All your sessions have ended."},
		{"all", url.Values{"everywhere": {"1"}}, true, "All your sessions have ended.", "Other sessions have not been ended."},
		{"absent", url.Values{"everywhere": {"1"}}, false, "No active browser session was found.", "All your sessions have ended."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLogoutFixture(t)
			w := f.post(t, tc.form, "", tc.cookie)
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, tc.want) || strings.Contains(body, tc.absent) {
				t.Fatalf("inaccurate scope: %d %s", w.Code, body)
			}
			if !tc.cookie && (len(f.sessions.revokedAll) != 0 || len(f.refresh.users) != 0) {
				t.Fatal("absent session revoked other sessions")
			}
		})
	}
}
func TestPF42LogoutExplainsConsequence(t *testing.T) {
	body := newLogoutFixture(t).get(t, url.Values{}, true).Body.String()
	for _, want := range []string{"Sign out of all sessions", "You will need to sign in again on your other devices.", `aria-describedby="everywhere-consequence"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing consequence: %s", want)
		}
	}
	if strings.Contains(body, "Sign out of every application") {
		t.Fatal("promises application logout")
	}
}
