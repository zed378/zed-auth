package ratelimit

import "testing"

func TestNetworkOf(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "ipv4", in: "203.0.113.7", want: "203.0.113.7"},
		{name: "mapped ipv4", in: "::ffff:203.0.113.7", want: "203.0.113.7"},
		{name: "ipv6 same /64", in: "2001:DB8:1:2:aaaa:bbbb:cccc:dddd", want: "2001:db8:1:2::/64"},
		{name: "ipv6 expanded", in: "2001:0db8:0001:0002:0000:0000:0000:0001", want: "2001:db8:1:2::/64"},
		{name: "ipv6 adjacent /64", in: "2001:db8:1:3::1", want: "2001:db8:1:3::/64"},
		{name: "zone", in: "fe80::1%eth0", want: "fe80::/64"},
		{name: "junk", in: "not-an-address", want: "not-an-address"},
		{name: "host port", in: "203.0.113.7:443", want: "203.0.113.7:443"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NetworkOf(tt.in); got != tt.want {
				t.Fatalf("NetworkOf(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNetworkOfGroupsAddressesWithinOneIPv6Prefix(t *testing.T) {
	if got, want := NetworkOf("2001:db8:1:2::1"), NetworkOf("2001:db8:1:2:ffff::1"); got != want {
		t.Fatalf("same /64 produced different keys: %q and %q", got, want)
	}
	if got, want := NetworkOf("2001:db8:1:2::1"), NetworkOf("2001:db8:1:3::1"); got == want {
		t.Fatalf("adjacent /64s share a key: %q", got)
	}
}
