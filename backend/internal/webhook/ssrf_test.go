package webhook

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// ssrfHost is allow-listed in every case below, so a refusal can only come
// from the address or URL rule under test.
const ssrfHost = "hooks.example.test"

func resolvesTo(addresses ...string) Resolver {
	answers := make([]net.IPAddr, 0, len(addresses))
	for _, address := range addresses {
		answers = append(answers, net.IPAddr{IP: net.ParseIP(address)})
	}
	return resolverFunc(func(context.Context, string) ([]net.IPAddr, error) { return answers, nil })
}

// nonPublicAddresses is checked at registration and again at delivery.
var nonPublicAddresses = []struct{ attack, address string }{
	{"cloud metadata", "169.254.169.254"},
	{"cloud metadata over IPv6", "fd00:ec2::254"},
	{"cloud metadata in shared address space", "100.100.100.200"},
	{"this host", "0.0.0.0"},
	{"broadcast", "255.255.255.255"},
	{"multicast", "224.0.0.1"},
	{"IPv6 unspecified", "::"},
	{"IPv6 multicast", "ff02::1"},

	// Each of these carries an IPv4 address that a gateway, tunnel or host
	// stack may unwrap and connect to.
	{"NAT64 loopback", "64:ff9b::7f00:1"},
	{"NAT64 metadata", "64:ff9b::a9fe:a9fe"},
	{"NAT64 local-use", "64:ff9b:1::a00:1"},
	{"6to4 loopback", "2002:7f00:1::"},
	{"6to4 private", "2002:c0a8:101::1"},
	{"Teredo", "2001:0:a00:1::1"},
	{"IPv4-compatible loopback", "::7f00:1"},
	{"IPv4-translated loopback", "::ffff:0:7f00:1"},
	{"IPv4-mapped metadata", "::ffff:169.254.169.254"},

	{"deprecated site-local", "fec0::1"},
	{"discard-only", "100::1"},
	{"benchmarking", "2001:2::1"},
	{"documentation", "3fff::1"},
	{"segment routing", "5f00::1"},
}

func TestNonPublicAddressesAreRefusedAtRegistration(t *testing.T) {
	for _, tc := range nonPublicAddresses {
		t.Run(tc.attack, func(t *testing.T) {
			byName := URLPolicy{AllowedHosts: []string{ssrfHost}, Resolver: resolvesTo(tc.address)}
			if err := byName.Validate(context.Background(), "https://"+ssrfHost+"/hook"); err == nil {
				t.Errorf("accepted a name resolving to %s", tc.address)
			}
			literal := tc.address
			if strings.Contains(literal, ":") {
				literal = "[" + literal + "]"
			}
			byLiteral := URLPolicy{AllowedHosts: []string{tc.address}}
			if err := byLiteral.Validate(context.Background(), "https://"+literal+"/hook"); err == nil {
				t.Errorf("accepted the literal %s", literal)
			}
		})
	}
}

// The delivery client is what protects an endpoint whose DNS changed after it
// was registered, so the same table runs through it. "non-public" is returned
// before the dialer is reached, so matching it shows no socket was opened.
func TestNonPublicAddressesAreRefusedAtDelivery(t *testing.T) {
	for _, tc := range nonPublicAddresses {
		t.Run(tc.attack, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			policy := URLPolicy{AllowedHosts: []string{ssrfHost}, Resolver: resolvesTo(tc.address)}
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+ssrfHost+"/hook", nil)
			if err != nil {
				t.Fatal(err)
			}
			response, err := policy.HTTPClient().Do(req)
			if err == nil {
				_ = response.Body.Close()
			}
			if err == nil || !strings.Contains(err.Error(), "non-public") {
				t.Fatalf("delivery to %s: error = %v, want a non-public refusal", tc.address, err)
			}
		})
	}
}

// Without these, a policy that refused everything would pass the tables above.
func TestPublicAddressesAreAccepted(t *testing.T) {
	for _, address := range []string{"93.184.216.34", "2606:4700::1111", "2001:4860:4860::8888"} {
		t.Run(address, func(t *testing.T) {
			policy := URLPolicy{AllowedHosts: []string{ssrfHost}, Resolver: resolvesTo(address)}
			if err := policy.Validate(context.Background(), "https://"+ssrfHost+"/hook"); err != nil {
				t.Fatalf("public address refused: %v", err)
			}
		})
	}
}

// netip.Prefix.Contains is false for any zoned address, so a zone would step
// around every prefix rule if it were not refused itself.
func TestAZonedAddressIsRefused(t *testing.T) {
	for _, address := range []string{"fe80::1%eth0", "2002:7f00:1::%eth0", "2606:4700::1111%eth0"} {
		policy := URLPolicy{AllowedHosts: []string{address}}
		raw := "https://[" + strings.Replace(address, "%", "%25", 1) + "]/hook"
		if err := policy.Validate(context.Background(), raw); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

// Every spelling is allow-listed and resolves to loopback, as a lenient system
// resolver would answer, so nothing but the address check can refuse it.
func TestAlternativeSpellingsOfLoopbackAreRefused(t *testing.T) {
	for _, host := range []string{"2130706433", "0177.0.0.1", "0x7f.1", "0x7f000001", "127.1", "127.0.0.1.", "１２７.0.0.1", "localhost"} {
		t.Run(host, func(t *testing.T) {
			policy := URLPolicy{AllowedHosts: []string{host}, Resolver: resolvesTo("127.0.0.1")}
			if err := policy.Validate(context.Background(), "https://"+host+"/hook"); err == nil {
				t.Fatalf("accepted %q", host)
			}
		})
	}
}

func TestDeceptiveURLsAreRefused(t *testing.T) {
	policy := URLPolicy{
		AllowedHosts: []string{ssrfHost, "*.wild.test", "*"},
		Resolver:     resolvesTo("93.184.216.34"),
	}
	for _, raw := range []string{
		"https://" + ssrfHost + ".evil.test/hook",
		"https://evil" + ssrfHost + "/hook",
		"https://sub." + ssrfHost + "/hook",
		"https://a.wild.test/hook",
		"https://*.wild.test/hook",
		"https://" + ssrfHost + "@evil.test/hook",
		"https://evil.test/?u=https://" + ssrfHost,
		"https://evil.test\\@" + ssrfHost + "/hook",
		"https://" + ssrfHost + "\\.evil.test/hook",
		"https://" + ssrfHost + "%2eevil.test/hook",
		"https://" + ssrfHost + "\t/hook",
		"https://" + ssrfHost + "\r\nHost: evil.test/hook",
		" https://" + ssrfHost + "/hook",
		"https:" + ssrfHost + "/hook",
		"//" + ssrfHost + "/hook",
		"https:///hook",
		"gopher://" + ssrfHost + "/hook",
		"file:///etc/passwd",
		"https://" + ssrfHost + ":22/hook",
		"https://" + ssrfHost + ":0443/hook",
	} {
		t.Run(raw, func(t *testing.T) {
			if err := policy.Validate(context.Background(), raw); err == nil {
				t.Fatalf("accepted %q", raw)
			}
		})
	}
	for _, raw := range []string{"https://" + ssrfHost + "/hook", "https://HOOKS.Example.Test.:443/hook"} {
		if err := policy.Validate(context.Background(), raw); err != nil {
			t.Errorf("refused the allow-listed %q: %v", raw, err)
		}
	}
}

func TestARedirectIsNeverRequested(t *testing.T) {
	var delivered, followed atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/internal" {
			followed.Add(1)
			return
		}
		delivered.Add(1)
		http.Redirect(w, r, "https://example.com/internal", http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	// The production client, with only the dial and the trusted root replaced:
	// the real dial refuses a loopback receiver.
	client := (URLPolicy{AllowedHosts: []string{"example.com"}}).HTTPClient()
	transport := client.Transport.(*http.Transport)
	transport.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}

	status, err := deliverWithClient(context.Background(), client, Endpoint{
		URL: "https://example.com/hook", SigningKey: []byte(strings.Repeat("s", 32)),
	}, Event{ID: "e1"}, time.Now())
	if status != http.StatusTemporaryRedirect || err == nil {
		t.Fatalf("delivery = %d, %v; want the 307 reported as a failure", status, err)
	}
	if delivered.Load() != 1 || followed.Load() != 0 {
		t.Fatalf("receiver hits = %d, redirect target hits = %d; want 1 and 0", delivered.Load(), followed.Load())
	}
}
