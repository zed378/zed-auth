package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zed378/zed-auth/backend/internal/config"
)

var _ clientIPLogger = (*slog.Logger)(nil)

type logEntry struct {
	msg  string
	args []any
}

type recordingClientIPLogger struct {
	errors []logEntry
	warns  []logEntry
}

func (l *recordingClientIPLogger) Error(msg string, args ...any) {
	l.errors = append(l.errors, logEntry{msg: msg, args: args})
}

func (l *recordingClientIPLogger) Warn(msg string, args ...any) {
	l.warns = append(l.warns, logEntry{msg: msg, args: args})
}

func hasMessageContaining(entries []logEntry, needle string) bool {
	for _, entry := range entries {
		if strings.Contains(entry.msg, needle) {
			return true
		}
	}
	return false
}

// How these tests can fail:
//   - If configureClientIP only logs the generic unconfigured warning without a
//     distinct Error for header-without-CIDRs, CIDRs-without-header, or
//     all-CIDRs-unparsable, the Error assertions fail.
//   - If a half configuration produces a configured resolver or trusts
//     forwarding headers anyway, Configured() / Of(r) fails.
func TestConfigureClientIPReportsHalfConfigurations(t *testing.T) {
	t.Run("neither configured logs warning only", func(t *testing.T) {
		log := &recordingClientIPLogger{}
		resolver := configureClientIP(log, config.HTTPConfig{})

		if resolver.Configured() {
			t.Fatal("expected unconfigured resolver")
		}
		if len(log.errors) != 0 {
			t.Fatalf("expected no errors when unconfigured, got %+v", log.errors)
		}
		if len(log.warns) != 1 {
			t.Fatalf("expected 1 warning, got %+v", log.warns)
		}
	})

	t.Run("header without trusted CIDRs logs clear error and warning", func(t *testing.T) {
		log := &recordingClientIPLogger{}
		resolver := configureClientIP(log, config.HTTPConfig{
			ClientIPHeader:    "CF-Connecting-IP",
			TrustedProxyCIDRs: []string{"  "},
		})

		if resolver.Configured() {
			t.Fatal("half-configured resolver must not report Configured()")
		}
		if !hasMessageContaining(log.errors, "AUTH_CLIENT_IP_HEADER is set without AUTH_TRUSTED_PROXY_CIDRS") {
			t.Fatalf("missing header-without-CIDRs error, got %+v", log.errors)
		}
		if len(log.warns) != 1 {
			t.Fatalf("expected generic warning alongside error, got %+v", log.warns)
		}

		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "172.18.0.1:41234"
		req.Header.Set("CF-Connecting-IP", "203.0.113.10")
		if got := resolver.Of(req); got != "172.18.0.1" {
			t.Fatalf("resolver.Of() = %q, want peer 172.18.0.1", got)
		}
	})

	t.Run("trusted CIDRs without header logs clear error and warning", func(t *testing.T) {
		log := &recordingClientIPLogger{}
		resolver := configureClientIP(log, config.HTTPConfig{
			TrustedProxyCIDRs: []string{"172.18.0.1/32"},
		})

		if resolver.Configured() {
			t.Fatal("half-configured resolver must not report Configured()")
		}
		if !hasMessageContaining(log.errors, "AUTH_TRUSTED_PROXY_CIDRS is set without AUTH_CLIENT_IP_HEADER") {
			t.Fatalf("missing CIDRs-without-header error, got %+v", log.errors)
		}
		if len(log.warns) != 1 {
			t.Fatalf("expected generic warning alongside error, got %+v", log.warns)
		}
	})

	t.Run("all CIDRs unparsable logs explicit all-unparsable error", func(t *testing.T) {
		log := &recordingClientIPLogger{}
		resolver := configureClientIP(log, config.HTTPConfig{
			ClientIPHeader:    "CF-Connecting-IP",
			TrustedProxyCIDRs: []string{"not-a-cidr", "999.999.999.999/32"},
		})

		if resolver.Configured() {
			t.Fatal("resolver with no parsable CIDRs must not report Configured()")
		}
		if !hasMessageContaining(log.errors, "all AUTH_TRUSTED_PROXY_CIDRS entries were unparsable") {
			t.Fatalf("missing all-unparsable error, got %+v", log.errors)
		}
		if len(log.errors) < 3 {
			t.Fatalf("expected per-entry errors plus all-unparsable error, got %+v", log.errors)
		}
		if len(log.warns) != 1 {
			t.Fatalf("expected generic warning alongside errors, got %+v", log.warns)
		}
	})

	t.Run("partial invalid CIDRs reports bad entry while keeping valid entries active", func(t *testing.T) {
		log := &recordingClientIPLogger{}
		resolver := configureClientIP(log, config.HTTPConfig{
			ClientIPHeader:    "CF-Connecting-IP",
			TrustedProxyCIDRs: []string{"not-a-cidr", "172.18.0.1/32"},
		})

		if !resolver.Configured() {
			t.Fatal("resolver with at least one valid CIDR and header must report Configured()")
		}
		if hasMessageContaining(log.errors, "all AUTH_TRUSTED_PROXY_CIDRS entries were unparsable") {
			t.Fatalf("unexpected all-unparsable error when a valid CIDR exists: %+v", log.errors)
		}
		if !hasMessageContaining(log.errors, "entry that is not a CIDR") {
			t.Fatalf("missing bad-entry error, got %+v", log.errors)
		}
		if len(log.warns) != 0 {
			t.Fatalf("expected no unconfigured warning, got %+v", log.warns)
		}
	})

	t.Run("valid configuration logs neither errors nor warnings", func(t *testing.T) {
		log := &recordingClientIPLogger{}
		resolver := configureClientIP(log, config.HTTPConfig{
			ClientIPHeader:    "CF-Connecting-IP",
			TrustedProxyCIDRs: []string{"172.18.0.1/32"},
		})

		if !resolver.Configured() {
			t.Fatal("expected Configured() == true")
		}
		if len(log.errors) != 0 || len(log.warns) != 0 {
			t.Fatalf("expected clean startup logs, got errors=%+v warns=%+v", log.errors, log.warns)
		}
	})
}
