package ratelimit

import "net/netip"

// NetworkOf returns the identity an address-keyed counter uses.
func NetworkOf(ip string) string {
	if ip == "" {
		return ""
	}

	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	if addr.Zone() != "" {
		addr = addr.WithZone("")
	}
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return ip
	}
	return prefix.String()
}
