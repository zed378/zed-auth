// Package webhook contains the security-sensitive primitives used by the
// outbound webhook worker. It deliberately has no general-purpose HTTP client:
// delivery must go through the DNS-pinning transport in this package.
package webhook

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Resolver is the DNS seam used both during registration and immediately
// before each outbound connection. Production uses net.DefaultResolver.
type Resolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

// URLPolicy is a positive host allow-list. Entries are exact DNS names or IP
// literals; wildcard suffixes are intentionally unsupported.
type URLPolicy struct {
	AllowedHosts []string
	Resolver     Resolver
}

func (p URLPolicy) resolver() Resolver {
	if p.Resolver != nil {
		return p.Resolver
	}
	return net.DefaultResolver
}

// Validate checks an endpoint at registration time. The delivery transport
// repeats DNS and address checks when connecting, so this is not relied on to
// close a DNS-rebinding window.
func (p URLPolicy) Validate(ctx context.Context, raw string) error {
	u, err := parseEndpoint(raw)
	if err != nil {
		return err
	}
	if !p.hostAllowed(u.Hostname()) {
		return errors.New("webhook host is not allow-listed")
	}
	_, err = p.resolvePublic(ctx, u.Hostname())
	return err
}

func parseEndpoint(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u == nil {
		return nil, errors.New("webhook URL is invalid")
	}
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return nil, errors.New("webhook URL must be an HTTPS URL without user information or a fragment")
	}
	if port := u.Port(); port != "" && port != "443" {
		return nil, errors.New("webhook URL must use port 443")
	}
	if u.Opaque != "" {
		return nil, errors.New("webhook URL is invalid")
	}
	return u, nil
}

func (p URLPolicy) hostAllowed(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		for _, allowed := range p.AllowedHosts {
			if a, e := netip.ParseAddr(strings.TrimSpace(allowed)); e == nil && a.Unmap() == ip.Unmap() {
				return true
			}
		}
		return false
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	for _, allowed := range p.AllowedHosts {
		candidate := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(allowed)), ".")
		if candidate == host && candidate != "" && !strings.Contains(candidate, "*") {
			return true
		}
	}
	return false
}

func (p URLPolicy) resolvePublic(ctx context.Context, host string) ([]netip.Addr, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		if !publicAddress(ip) {
			return nil, errors.New("webhook destination resolves to a non-public address")
		}
		return []netip.Addr{ip}, nil
	}
	answers, err := p.resolver().LookupIPAddr(ctx, host)
	if err != nil || len(answers) == 0 {
		return nil, errors.New("webhook destination could not be resolved")
	}
	ips := make([]netip.Addr, 0, len(answers))
	for _, answer := range answers {
		ip, ok := netip.AddrFromSlice(answer.IP)
		if !ok {
			return nil, errors.New("webhook destination returned an invalid address")
		}
		ip = ip.Unmap()
		if !publicAddress(ip) {
			// Reject the complete answer set. Ignoring a private answer when a
			// public one is also present leaves selection to the dialer.
			return nil, errors.New("webhook destination resolves to a non-public address")
		}
		ips = append(ips, ip)
	}
	return ips, nil
}

// allocatedIPv6 is the only IPv6 space IANA has allocated for global unicast.
// Requiring it refuses, without listing them, the ranges that carry an IPv4
// address inside an IPv6 one (NAT64, IPv4-compatible, IPv4-translated), which a
// gateway may unwrap to a private destination. Go reports all of them as global
// unicast.
var allocatedIPv6 = netip.MustParsePrefix("2000::/3")

// blockedPrefixes are the IANA special-purpose ranges the netip predicates and
// allocatedIPv6 let through. 2001::/23 includes Teredo and 2002::/16 is 6to4;
// both also embed an IPv4 address.
var blockedPrefixes = mustPrefixes(
	"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24",
	"192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24",
	"240.0.0.0/4", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20",
)

func mustPrefixes(values ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		out = append(out, netip.MustParsePrefix(value))
	}
	return out
}

func publicAddress(ip netip.Addr) bool {
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	// Contains is false for any zoned address, so this refuses those too. The
	// loop below would let them through.
	if ip.Is6() && !allocatedIPv6.Contains(ip) {
		return false
	}
	for _, prefix := range blockedPrefixes {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// HTTPClient returns a client that resolves and validates the destination on
// every new connection, pins the socket to a validated IP, bypasses proxy
// environment variables, and never follows redirects. Keep-alives are off so
// each delivery rechecks DNS instead of reusing a connection established under
// an earlier answer.
func (p URLPolicy) HTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: -1}
	transport := &http.Transport{
		Proxy:                 nil,
		DisableKeepAlives:     true,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil || port != "443" || !p.hostAllowed(host) {
				return nil, errors.New("webhook connection target is not allowed")
			}
			ips, err := p.resolvePublic(ctx, host)
			if err != nil {
				return nil, err
			}
			var last error
			for _, ip := range ips {
				conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), strconv.Itoa(443)))
				if dialErr == nil {
					return conn, nil
				}
				last = dialErr
			}
			if last == nil {
				last = fmt.Errorf("webhook destination has no usable address")
			}
			return nil, last
		},
	}
	return &http.Client{
		Transport: transport,
		Timeout:   15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
