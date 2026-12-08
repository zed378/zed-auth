package login

import (
	"context"
	"errors"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/user"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPF41PolicyAndRecovery(t *testing.T) {
	h := newFixture(t).handler
	h.Password = &PasswordFlow{Lookup: func(context.Context, string, time.Time) (user.Claim, error) {
		return user.Claim{OrgID: testOrgID, Purpose: user.PurposeInvite}, nil
	}}
	h.Policies = fakePolicies{policy: authn.Policy{MinLength: 23, RequireUppercase: true}}
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.SetPassword(w, httptest.NewRequest(http.MethodGet, "/password/set?token=private-link", nil))
		return w
	}
	t.Run("policy before submit", func(t *testing.T) {
		w := get()
		for _, want := range []string{"At least 23 characters", "An uppercase letter", "aria-describedby="} {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("missing %q", want)
			}
		}
		if w.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Error("missing referrer protection")
		}
	})
	t.Run("policy unavailable", func(t *testing.T) {
		h.DB = fakeTenant{err: errors.New("private database detail")}
		w := get()
		if w.Code != 500 || strings.Contains(w.Body.String(), "private database detail") {
			t.Error("policy failure must fail closed")
		}
	})
	t.Run("invalid link recovery", func(t *testing.T) {
		h.Password.Lookup = func(context.Context, string, time.Time) (user.Claim, error) {
			return user.Claim{}, errors.New("expired")
		}
		body := get().Body.String()
		for _, want := range []string{"Open the application", "Forgot password"} {
			if !strings.Contains(body, want) {
				t.Errorf("missing recovery guidance %q", want)
			}
		}
		if strings.Contains(body, "private-link") {
			t.Error("token leaked")
		}
	})
}
