//go:build integration

package ratelimit

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestLimiterCountsOneIPv6Slash64IntoOneRedisKey(t *testing.T) {
	l, rdb, _ := limiter(t)
	ctx := context.Background()
	now := time.Now()

	const (
		addr1       = "2001:db8:1:2:aaaa:bbbb:cccc:dddd"
		addr2       = "2001:db8:1:2:1111:2222:3333:4444"
		addr3       = "2001:db8:1:2::99"
		neighbourV6 = "2001:db8:1:3::1"
		wantKey     = "ratelimit:login:ip:2001:db8:1:2::/64"
	)

	// Distinct email per failure keeps PerAddress below its threshold so only
	// the per-IP bound drives the cooldown.
	for i := range PerIP.Free {
		l.Fail(ctx, fmt.Sprintf("v6-user-%d@example.test", i), addr1, now)
	}

	if d, _ := l.Check(ctx, "v6-second@example.test", addr2, now); !d.Allowed {
		t.Fatal("attempt spending the final allowance was refused before Fail")
	}
	started, bound := l.Fail(ctx, "v6-second@example.test", addr2, now)
	if !started || bound != BoundIP {
		t.Fatalf("Fail from second address in /64 = (started=%v, bound=%q), want (true, %q)", started, bound, BoundIP)
	}

	d, which := l.Check(ctx, "v6-third@example.test", addr3, now)
	if d.Allowed || which != BoundIP {
		t.Fatalf("third address in same /64 Check = (allowed=%v, bound=%q), want (false, %q)", d.Allowed, which, BoundIP)
	}

	if d, _ := l.Check(ctx, "v6-neigh@example.test", neighbourV6, now); !d.Allowed {
		t.Fatal("neighbouring /64 was refused by exhausted /64")
	}

	keys, err := rdb.Keys(ctx, "ratelimit:login:ip:*").Result()
	if err != nil {
		t.Fatalf("listing ip keys: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("ip keys = %v (count %d), want 1 shared /64 key", keys, len(keys))
	}
	if keys[0] != wantKey {
		t.Errorf("redis key = %q, want %q", keys[0], wantKey)
	}
	for _, full := range []string{addr1, addr2, addr3, "aaaa:bbbb:cccc:dddd", "1111:2222:3333:4444"} {
		if strings.Contains(keys[0], full) {
			t.Errorf("redis key %q contains full host address %q", keys[0], full)
		}
	}
}
