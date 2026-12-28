package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/audit"
)

type resolverFunc func(context.Context, string) ([]net.IPAddr, error)

func (f resolverFunc) LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	return f(ctx, host)
}

func TestValidateRejectsUnsafeURLShapes(t *testing.T) {
	policy := URLPolicy{AllowedHosts: []string{"hooks.example.test"}, Resolver: resolverFunc(func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	})}
	for _, raw := range []string{
		"http://hooks.example.test/hook",
		"https://user:pass@hooks.example.test/hook",
		"https://hooks.example.test:8443/hook",
		"https://other.example.test/hook",
		"https://hooks.example.test/hook#fragment",
	} {
		t.Run(raw, func(t *testing.T) {
			if err := policy.Validate(context.Background(), raw); err == nil {
				t.Fatalf("Validate(%q) unexpectedly succeeded", raw)
			}
		})
	}
}

func TestValidateRejectsPrivateAndSpecialDestinationAddresses(t *testing.T) {
	for _, rawIP := range []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "192.0.2.10", "198.18.0.1",
		"::1", "fc00::1", "fe80::1", "2001:db8::1", "::ffff:127.0.0.1",
	} {
		t.Run(rawIP, func(t *testing.T) {
			ip := net.ParseIP(rawIP)
			if ip == nil {
				t.Fatalf("test IP %q is invalid", rawIP)
			}
			host := rawIP
			if strings.Contains(rawIP, ":") {
				host = "[" + rawIP + "]"
			}
			policy := URLPolicy{AllowedHosts: []string{rawIP}}
			if err := policy.Validate(context.Background(), "https://"+host+"/hook"); err == nil {
				t.Fatalf("Validate accepted blocked address %s", rawIP)
			}
		})
	}
}

func TestValidateRejectsMixedPublicAndPrivateDNSAnswers(t *testing.T) {
	policy := URLPolicy{AllowedHosts: []string{"hooks.example.test"}, Resolver: resolverFunc(func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("10.0.0.8")}}, nil
	})}
	if err := policy.Validate(context.Background(), "https://hooks.example.test/hook"); err == nil {
		t.Fatal("a mixed DNS response must fail closed")
	}
}

func TestTransportReResolvesAtDialTimeAndRejectsDNSRebinding(t *testing.T) {
	lookups := 0
	policy := URLPolicy{
		AllowedHosts: []string{"hooks.example.test"},
		Resolver: resolverFunc(func(context.Context, string) ([]net.IPAddr, error) {
			lookups++
			if lookups == 1 { // registration-time answer
				return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
			}
			return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
		}),
	}
	if err := policy.Validate(context.Background(), "https://hooks.example.test/hook"); err != nil {
		t.Fatalf("initial public DNS answer rejected: %v", err)
	}
	u, _ := url.Parse("https://hooks.example.test/hook")
	req := httptest.NewRequest(http.MethodGet, u.String(), nil)
	req, _ = http.NewRequest(http.MethodGet, u.String(), nil)
	_, err := policy.HTTPClient().Do(req)
	if err == nil || !strings.Contains(err.Error(), "non-public") {
		t.Fatalf("rebinding attempt error = %v, want non-public address rejection", err)
	}
	if lookups != 2 {
		t.Fatalf("DNS lookups = %d, want registration plus connection", lookups)
	}
}

func TestDeliverSignsTimestampAndRedactsSensitivePayload(t *testing.T) {
	key := []byte(strings.Repeat("s", 32))
	request, err := buildRequest(context.Background(), Endpoint{URL: "https://hooks.example.test/hook", SigningKey: key}, Event{ID: "e1", OrgID: "org", Type: "user.login.success", Data: map[string]any{"password": "do-not-send", "nested": map[string]any{"safe": "ok", "attributes": map[string]any{"x": "do-not-send"}}}}, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if request.Header.Get("X-Zed-Webhook-Timestamp") != "1700000000" {
		t.Fatalf("timestamp = %q", request.Header.Get("X-Zed-Webhook-Timestamp"))
	}
	body, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "do-not-send") || !strings.Contains(string(body), "[REDACTED]") {
		t.Fatalf("payload redaction failed: %s", body)
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte("1700000000."))
	_, _ = mac.Write(body)
	want := "v1=" + hex.EncodeToString(mac.Sum(nil))
	if got := request.Header.Get("X-Zed-Webhook-Signature"); !hmac.Equal([]byte(got), []byte(want)) {
		t.Fatalf("signature = %q, want %q", got, want)
	}
}

func TestRetryDelayIsBoundedAndStopsOutsideAttemptLimit(t *testing.T) {
	if got := RetryDelay(0); got != 0 {
		t.Fatalf("attempt zero delay = %v", got)
	}
	if got := RetryDelay(MaxAttempts + 1); got != 0 {
		t.Fatalf("attempt above bound delay = %v", got)
	}
	if got := RetryDelay(4); got != 8*time.Second {
		t.Fatalf("attempt four delay = %v, want 8s", got)
	}
}

func TestHTTPClientNeverFollowsReceiverRedirects(t *testing.T) {
	client := (URLPolicy{AllowedHosts: []string{"hooks.example.test"}}).HTTPClient()
	if err := client.CheckRedirect(nil, []*http.Request{{}}); err != http.ErrUseLastResponse {
		t.Fatalf("redirect policy = %v, want http.ErrUseLastResponse", err)
	}
}

func TestShortSigningKeyIsRejectedBeforeNetwork(t *testing.T) {
	_, err := Deliver(context.Background(), URLPolicy{}, Endpoint{URL: "https://example.test/hook", SigningKey: []byte("short")}, Event{}, time.Now())
	if err != ErrSigningKeyTooShort {
		t.Fatalf("Deliver error = %v, want ErrSigningKeyTooShort", err)
	}
}

func TestWebhookEventType(t *testing.T) {
	tests := []struct {
		event audit.EventType
		want  string
		ok    bool
	}{
		{audit.EventUserCreated, "user.created", true},
		{audit.EventUserDeactivated, "user.deactivated", true},
		{audit.EventRoleAssigned, "role.assigned", true},
		{audit.EventRoleRevoked, "role.revoked", true},
		{audit.EventLoginSucceeded, "login.success", true},
		{audit.EventLoginFailed, "login.failed", true},
		{audit.EventUserUpdated, "", false},
		{"webhook.endpoint.created", "", false},
		{"webhook.endpoint.updated", "", false},
		{"webhook.endpoint.deleted", "", false},
		{"webhook.endpoint.disabled", "", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.event), func(t *testing.T) {
			got, ok := WebhookEventType(tt.event)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("WebhookEventType(%q) = (%q, %v), want (%q, %v)", tt.event, got, ok, tt.want, tt.ok)
			}
		})
	}
}
