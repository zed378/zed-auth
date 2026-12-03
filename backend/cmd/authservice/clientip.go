package main

import (
	"strings"

	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/httpserver"
)

type clientIPLogger interface {
	Error(msg string, args ...any)
	Warn(msg string, args ...any)
}

// configureClientIP builds the ClientIP resolver and logs distinct startup
// errors for half-configurations while still allowing the service to boot.
func configureClientIP(log clientIPLogger, cfg config.HTTPConfig) httpserver.ClientIP {
	clientIP, badCIDRs := httpserver.NewClientIP(cfg.ClientIPHeader, cfg.TrustedProxyCIDRs)

	hasHeader := strings.TrimSpace(cfg.ClientIPHeader) != ""
	nonEmptyCIDRs := 0
	for _, raw := range cfg.TrustedProxyCIDRs {
		if strings.TrimSpace(raw) != "" {
			nonEmptyCIDRs++
		}
	}
	hasCIDRs := nonEmptyCIDRs > 0
	allCIDRsUnparsable := hasCIDRs && len(badCIDRs) == nonEmptyCIDRs

	if hasHeader && !hasCIDRs {
		log.Error("AUTH_CLIENT_IP_HEADER is set without AUTH_TRUSTED_PROXY_CIDRS; forwarding header is ignored",
			"header", strings.TrimSpace(cfg.ClientIPHeader),
			"remedy", "set AUTH_TRUSTED_PROXY_CIDRS to the proxy CIDR(s), or clear AUTH_CLIENT_IP_HEADER")
	}
	if hasCIDRs && !hasHeader {
		log.Error("AUTH_TRUSTED_PROXY_CIDRS is set without AUTH_CLIENT_IP_HEADER; forwarding header cannot be identified",
			"remedy", "set AUTH_CLIENT_IP_HEADER to the proxy header (for example CF-Connecting-IP), or clear AUTH_TRUSTED_PROXY_CIDRS")
	}

	for _, bad := range badCIDRs {
		// Reported rather than dropped: narrowing the trusted set to nothing
		// looks identical to working and would quietly turn every user into
		// one IP.
		remedy := "correct or remove it; the other entries are still in use"
		if allCIDRsUnparsable {
			remedy = "correct or remove it; no valid trusted proxy CIDRs remain"
		} else if !hasHeader {
			remedy = "correct or remove it, and set AUTH_CLIENT_IP_HEADER to enable client IP resolution"
		}
		log.Error("AUTH_TRUSTED_PROXY_CIDRS contains an entry that is not a CIDR",
			"entry", bad, "remedy", remedy)
	}

	if allCIDRsUnparsable {
		log.Error("all AUTH_TRUSTED_PROXY_CIDRS entries were unparsable; client IP header resolution is disabled",
			"remedy", "fix AUTH_TRUSTED_PROXY_CIDRS so at least one valid CIDR parses")
	}

	if !clientIP.Configured() {
		// Loud, and it does NOT disable the per-IP bound. A limiter that
		// quietly turns itself off is worse than one that is loudly
		// misconfigured — the second gets fixed.
		log.Warn("no client IP source is configured; per-IP rate limiting will treat "+
			"every request as one client if anything is proxying in front of this service",
			"remedy", "set AUTH_CLIENT_IP_HEADER and AUTH_TRUSTED_PROXY_CIDRS")
	}
	return clientIP
}
