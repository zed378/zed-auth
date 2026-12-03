package login

import (
	"fmt"
	"html/template"
	"strings"
	"testing"

	"github.com/zed378/zed-auth/backend/internal/audit"
)

func TestRouterClientIP_IPv6Slash64HostRotationSharesBound(t *testing.T) {
	const trustedGateway = "172.18.0.1/32"
	f, limiter, router := routedLoginFixture(t, "CF-Connecting-IP", []string{trustedGateway})

	sentIPs := make([]string, 0, attemptsBeforeRefusal)
	for i := 0; i < attemptsBeforeRefusal; i++ {
		clientIP := fmt.Sprintf("2001:db8:1:2:aaaa:bbbb:cccc:%x", i+1)
		sentIPs = append(sentIPs, clientIP)

		w := postLoginViaRouter(
			router,
			fmt.Sprintf("172.18.0.1:%d", 44000+i),
			true,
			"CF-Connecting-IP",
			clientIP,
			fmt.Sprintf("v6-rot-%d@example.test", i),
		)
		if strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
			t.Fatalf("attempt %d/%d was rate-limited inside allowance", i+1, attemptsBeforeRefusal)
		}
		if !strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
			t.Fatalf("attempt %d did not reach credential check:\n%s", i+1, w.Body.String())
		}
	}

	if len(limiter.failed) != attemptsBeforeRefusal {
		t.Fatalf("recorded %d failures, want %d", len(limiter.failed), attemptsBeforeRefusal)
	}
	for i, gotIP := range limiter.failed {
		if gotIP != sentIPs[i] {
			t.Fatalf("failure %d recorded IP %q, want full address %q", i, gotIP, sentIPs[i])
		}
	}

	// Audit logs must retain the exact client address for incident forensics
	// rather than collapsing it to the rate-limit prefix.
	var failedAuditIPs []string
	var lockedOutIPs []string
	for _, ev := range f.auditor.events {
		switch ev.Type {
		case audit.EventLoginFailed:
			failedAuditIPs = append(failedAuditIPs, ev.IP)
		case audit.EventUserLockedOut:
			lockedOutIPs = append(lockedOutIPs, ev.IP)
		}
	}
	if len(failedAuditIPs) != attemptsBeforeRefusal {
		t.Fatalf("recorded %d failed-login audit events, want %d", len(failedAuditIPs), attemptsBeforeRefusal)
	}
	for i, gotIP := range failedAuditIPs {
		if gotIP != sentIPs[i] || strings.Contains(gotIP, "/64") {
			t.Fatalf("audit failure %d recorded IP %q, want exact full address %q", i, gotIP, sentIPs[i])
		}
	}
	if len(lockedOutIPs) != 1 || lockedOutIPs[0] != sentIPs[attemptsBeforeRefusal-1] {
		t.Fatalf("lockout audit IPs = %v, want [%q]", lockedOutIPs, sentIPs[attemptsBeforeRefusal-1])
	}

	refused := postLoginViaRouter(
		router,
		"172.18.0.1:44999",
		true,
		"CF-Connecting-IP",
		"2001:db8:1:2:dead:beef:cafe:9999",
		"v6-rot-over@example.test",
	)
	if !strings.Contains(refused.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
		t.Fatalf("rotated host inside exhausted /64 was not rate-limited:\n%s", refused.Body.String())
	}
	if len(limiter.failed) != attemptsBeforeRefusal {
		t.Fatalf("rate-limited request recorded an extra failure (%d total)", len(limiter.failed))
	}

	neighbour := postLoginViaRouter(
		router,
		"172.18.0.1:45000",
		true,
		"CF-Connecting-IP",
		"2001:db8:1:3::1",
		"v6-neighbour@example.test",
	)
	if strings.Contains(neighbour.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
		t.Fatal("neighbouring /64 was locked out by exhausted /64")
	}
	if !strings.Contains(neighbour.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
		t.Fatalf("neighbouring /64 did not reach credential check:\n%s", neighbour.Body.String())
	}
	lastEvent := f.auditor.events[len(f.auditor.events)-1]
	if lastEvent.Type != audit.EventLoginFailed || lastEvent.IP != "2001:db8:1:3::1" {
		t.Fatalf("neighbour audit event = %+v, want login failed with IP 2001:db8:1:3::1", lastEvent)
	}
}

func TestRouterClientIP_EquivalentAddressSpellingsShareCounter(t *testing.T) {
	const trustedGateway = "172.18.0.1/32"

	t.Run("ipv6 case and expansion", func(t *testing.T) {
		f, limiter, router := routedLoginFixture(t, "CF-Connecting-IP", []string{trustedGateway})
		spellings := []string{
			"2001:db8:1:2::1",
			"2001:DB8:1:2::1",
			"2001:0db8:0001:0002:0000:0000:0000:0001",
			"2001:0DB8:0001:0002:0:0:0:1",
		}

		for i := 0; i < attemptsBeforeRefusal; i++ {
			hdr := spellings[i%len(spellings)]
			w := postLoginViaRouter(
				router,
				fmt.Sprintf("172.18.0.1:%d", 46000+i),
				true,
				"CF-Connecting-IP",
				hdr,
				fmt.Sprintf("spell-v6-%d@example.test", i),
			)
			if strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
				t.Fatalf("attempt %d/%d (%q) was rate-limited unexpectedly", i+1, attemptsBeforeRefusal, hdr)
			}
			if !strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
				t.Fatalf("attempt %d (%q) did not reach credential check:\n%s", i+1, hdr, w.Body.String())
			}
		}

		for i, gotIP := range limiter.failed {
			if gotIP != "2001:db8:1:2::1" {
				t.Fatalf("failure %d recorded %q, want canonical 2001:db8:1:2::1", i, gotIP)
			}
		}
		for _, ev := range f.auditor.events {
			if ev.Type == audit.EventLoginFailed && ev.IP != "2001:db8:1:2::1" {
				t.Fatalf("audit recorded non-canonical IP %q, want 2001:db8:1:2::1", ev.IP)
			}
		}

		refused := postLoginViaRouter(
			router,
			"172.18.0.1:46999",
			true,
			"CF-Connecting-IP",
			"2001:0DB8:0001:0002::1",
			"spell-v6-over@example.test",
		)
		if !strings.Contains(refused.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
			t.Fatalf("expanded uppercase spelling was not rate-limited:\n%s", refused.Body.String())
		}
		if len(limiter.failed) != attemptsBeforeRefusal {
			t.Fatalf("rate-limited request recorded another failure (%d total)", len(limiter.failed))
		}
	})

	t.Run("ipv4 and ipv4-mapped ipv6", func(t *testing.T) {
		_, limiter, router := routedLoginFixture(t, "CF-Connecting-IP", []string{trustedGateway})
		spellings := []string{
			"203.0.113.10",
			"::ffff:203.0.113.10",
			"::FFFF:203.0.113.10",
			"::ffff:cb00:710a",
			"0000:0000:0000:0000:0000:ffff:cb00:710a",
		}

		for i := 0; i < attemptsBeforeRefusal; i++ {
			hdr := spellings[i%len(spellings)]
			w := postLoginViaRouter(
				router,
				fmt.Sprintf("172.18.0.1:%d", 47000+i),
				true,
				"CF-Connecting-IP",
				hdr,
				fmt.Sprintf("spell-v4-%d@example.test", i),
			)
			if strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
				t.Fatalf("attempt %d/%d (%q) was rate-limited unexpectedly", i+1, attemptsBeforeRefusal, hdr)
			}
			if !strings.Contains(w.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
				t.Fatalf("attempt %d (%q) did not reach credential check:\n%s", i+1, hdr, w.Body.String())
			}
		}

		for _, probe := range []string{"::ffff:203.0.113.10", "203.0.113.10"} {
			refused := postLoginViaRouter(
				router,
				"172.18.0.1:47998",
				true,
				"CF-Connecting-IP",
				probe,
				"spell-v4-over@example.test",
			)
			if !strings.Contains(refused.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
				t.Fatalf("probe %q was not rate-limited after mapped-IPv4 exhaustion:\n%s", probe, refused.Body.String())
			}
		}
		if len(limiter.failed) != attemptsBeforeRefusal {
			t.Fatalf("rate-limited requests recorded extra failures (%d total)", len(limiter.failed))
		}

		other := postLoginViaRouter(
			router,
			"172.18.0.1:47999",
			true,
			"CF-Connecting-IP",
			"203.0.113.11",
			"spell-v4-other@example.test",
		)
		if strings.Contains(other.Body.String(), template.HTMLEscapeString(MsgRateLimited)) {
			t.Fatal("distinct IPv4 address was affected by 203.0.113.10 counter")
		}
		if !strings.Contains(other.Body.String(), template.HTMLEscapeString(MsgCredentials)) {
			t.Fatalf("distinct IPv4 address did not reach credential check:\n%s", other.Body.String())
		}
	})
}
