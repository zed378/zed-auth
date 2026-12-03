package login

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/httpserver"
	"github.com/zed378/zed-auth/backend/internal/ratelimit"
	"github.com/zed378/zed-auth/backend/internal/social"
)

type countedSocialQuota struct {
	quota  ratelimit.Quota
	counts map[string]int
	keys   []string
}

func (q *countedSocialQuota) Consume(_ context.Context, key string, now time.Time) ratelimit.Verdict {
	q.keys = append(q.keys, key)
	q.counts[key]++
	return q.quota.Decide(q.counts[key], now)
}

func TestSocialStartQuotaSharesIPv6Slash64(t *testing.T) {
	f, _, _, _ := socialFixture(t, social.Google)
	quota := &countedSocialQuota{
		quota:  ratelimit.Quota{Limit: 2, Window: time.Minute},
		counts: map[string]int{},
	}
	f.handler.Social.Quota = quota

	resolver, bad := httpserver.NewClientIP("CF-Connecting-IP", []string{"172.18.0.1/32"})
	if len(bad) != 0 || !resolver.Configured() {
		t.Fatalf("unexpected client IP setup: bad=%v configured=%v", bad, resolver.Configured())
	}
	f.handler.IP = resolver

	srv := httpserver.New(config.HTTPConfig{Addr: "127.0.0.1:0", WriteTimeout: time.Minute}, httpserver.Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Health: &httpserver.Health{},
		Social: http.HandlerFunc(f.handler.SocialLogin),
	})
	router := srv.Handler()

	startFrom := func(clientIP string, port int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, SocialPath+"google?request="+testPendingID, nil)
		r.RemoteAddr = fmt.Sprintf("172.18.0.1:%d", port)
		r.Header.Set("CF-Connecting-IP", clientIP)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}

	for i, ip := range []string{
		"2001:db8:1:2:aaaa:bbbb:cccc:1",
		"2001:db8:1:2:1111:2222:3333:2",
	} {
		w := startFrom(ip, 48000+i)
		if w.Code != http.StatusFound {
			t.Fatalf("attempt %d from %s: status = %d, want %d\n%s", i+1, ip, w.Code, http.StatusFound, w.Body.String())
		}
	}

	refused := startFrom("2001:db8:1:2:ffff:ffff:ffff:3", 48002)
	if refused.Code == http.StatusFound || refused.Header().Get("Location") != "" || !strings.Contains(refused.Body.String(), MsgSocial) {
		t.Fatalf("third address in same /64 was not rate-limited: status=%d location=%q body=%s",
			refused.Code, refused.Header().Get("Location"), refused.Body.String())
	}

	neighbour := startFrom("2001:db8:1:3::1", 48003)
	if neighbour.Code != http.StatusFound {
		t.Fatalf("neighbouring /64 was affected by exhausted /64: status=%d\n%s", neighbour.Code, neighbour.Body.String())
	}

	wantKeys := []string{
		"google:2001:db8:1:2::/64",
		"google:2001:db8:1:2::/64",
		"google:2001:db8:1:2::/64",
		"google:2001:db8:1:3::/64",
	}
	if len(quota.keys) != len(wantKeys) {
		t.Fatalf("quota keys = %v, want %v", quota.keys, wantKeys)
	}
	for i, want := range wantKeys {
		if quota.keys[i] != want {
			t.Errorf("quota key[%d] = %q, want %q", i, quota.keys[i], want)
		}
	}
}
