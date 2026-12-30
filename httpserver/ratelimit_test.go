package httpserver

import (
	"fmt"
	"testing"
	"time"
)

func TestIPRateLimiterKey(t *testing.T) {
	const limit = 5

	// f sends one request per address and checks how many pass.
	f := func(ips []string, want int) {
		t.Helper()
		l := NewIPRateLimiter(limit, time.Minute)
		allowed := 0
		for _, ip := range ips {
			if l.Allow(ip) {
				allowed++
			}
		}
		if allowed != want {
			t.Fatalf("%d requests allowed; want %d (first address %q)", allowed, want, ips[0])
		}
	}
	addresses := func(format string) []string {
		ips := make([]string, 20)
		for i := range ips {
			ips[i] = fmt.Sprintf(format, i+1)
		}
		return ips
	}

	f(addresses("2001:db8:1:2::%x"), limit)
	f(addresses("2001:db8:1:%x::1"), 20)
	f(addresses("203.0.113.%d"), 20)
	f(addresses("::ffff:203.0.113.%d"), 20)
	f([]string{"203.0.113.1", "::ffff:203.0.113.1", "203.0.113.1", "::ffff:203.0.113.1", "203.0.113.1", "::ffff:203.0.113.1"}, limit)
	// ClientIP answers "" on a malformed peer: those share one count.
	f(make([]string, 20), limit)
}
