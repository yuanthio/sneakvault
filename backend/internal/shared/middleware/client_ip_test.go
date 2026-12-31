package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func newTestProxies(t *testing.T, entries ...string) *TrustedProxies {
	t.Helper()
	p, err := NewTrustedProxies(entries, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNewTrustedProxiesRejectsUnsafeEntries(t *testing.T) {
	for _, entries := range [][]string{
		{"0.0.0.0/0"}, {"::/0"}, {"0.0.0.0"}, {"::"}, {"::ffff:0.0.0.0"}, {"::ffff:0.0.0.0/96"},
		{"fe80::1%eth0"}, {"10.0.0.0/33"}, {"10.0.0.256"}, {"*"}, {"http://nginx"}, {"nginx:80"},
		{"none", "nginx"},
	} {
		if _, err := NewTrustedProxies(entries, zerolog.Nop()); err == nil {
			t.Errorf("%v: expected error", entries)
		}
	}
}

func TestTrustedProxiesClientIP(t *testing.T) {
	p := newTestProxies(t, "10.0.0.2", "192.168.10.0/24", "fd00::2")
	cases := []struct {
		name, peer string
		forwarded  []string
		want       string
	}{
		{"direct client", "203.0.113.9:1234", nil, "203.0.113.9"},
		{"spoofed by direct client", "203.0.113.9:1234", []string{"1.1.1.1"}, "203.0.113.9"},
		{"spoofed by neighbour container", "10.0.0.3:1234", []string{"1.1.1.1"}, "10.0.0.3"},
		{"proxy without header", "10.0.0.2:1234", nil, "10.0.0.2"},
		{"via proxy", "10.0.0.2:1234", []string{"198.51.100.7"}, "198.51.100.7"},
		{"spoofed prefix via proxy", "10.0.0.2:1234", []string{"1.1.1.1, 198.51.100.7"}, "198.51.100.7"},
		{"spoofed extra header line", "10.0.0.2:1234", []string{"1.1.1.1", "198.51.100.7"}, "198.51.100.7"},
		{"proxy chain", "10.0.0.2:1234", []string{"1.1.1.1, 198.51.100.7, 192.168.10.5"}, "198.51.100.7"},
		{"all hops trusted", "10.0.0.2:1234", []string{"192.168.10.5"}, "192.168.10.5"},
		{"garbage", "10.0.0.2:1234", []string{"198.51.100.7, unknown"}, "10.0.0.2"},
		{"garbage left of trusted hop", "10.0.0.2:1234", []string{"x, 192.168.10.5"}, "192.168.10.5"},
		{"zoned hop", "10.0.0.2:1234", []string{"fe80::1%eth0"}, "10.0.0.2"},
		{"canonical ipv6", "[fd00::2]:1234", []string{"2001:DB8:0:0::1"}, "2001:db8::1"},
		{"mapped ipv4", "[::ffff:10.0.0.2]:1234", []string{"::ffff:198.51.100.7"}, "198.51.100.7"},
		{"bad peer", "pipe", []string{"1.1.1.1"}, ""},
	}
	for _, tc := range cases {
		if got := p.clientIP(tc.peer, tc.forwarded); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}

	for _, none := range []*TrustedProxies{newTestProxies(t), newTestProxies(t, "none")} {
		if got := none.clientIP("10.0.0.2:1234", []string{"1.1.1.1"}); got != "10.0.0.2" {
			t.Errorf("no proxies: got %q", got)
		}
	}
}

func TestTrustedProxyHostnameFollowsDNS(t *testing.T) {
	p := newTestProxies(t, "Nginx")
	ctx := context.Background()
	var answer []netip.Addr
	p.lookup = func(_ context.Context, _, host string) ([]netip.Addr, error) {
		if host != "nginx" || answer == nil {
			return nil, errors.New("no such host")
		}
		return answer, nil
	}
	forwarded := []string{"198.51.100.7"}
	expect := func(peer, want string) {
		t.Helper()
		if got := p.clientIP(peer+":80", forwarded); got != want {
			t.Fatalf("peer %s: got %q want %q", peer, got, want)
		}
	}

	// Nginx is not up yet.
	expect("172.18.0.5", "172.18.0.5")
	p.refresh(ctx)
	expect("172.18.0.5", "172.18.0.5")

	answer = []netip.Addr{netip.MustParseAddr("172.18.0.5")}
	p.refresh(ctx)
	expect("172.18.0.5", "198.51.100.7")

	// Nginx moved; its old address loses trust.
	answer = []netip.Addr{netip.MustParseAddr("172.18.0.9")}
	p.refresh(ctx)
	expect("172.18.0.9", "198.51.100.7")
	expect("172.18.0.5", "172.18.0.5")

	answer = nil
	p.refresh(ctx)
	expect("172.18.0.9", "172.18.0.9")

	answer = []netip.Addr{netip.MustParseAddr("203.0.113.50")}
	p.refresh(ctx)
	expect("203.0.113.50", "203.0.113.50")
}

func TestWatchResolvesInBackground(t *testing.T) {
	p := newTestProxies(t, "nginx")
	p.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("172.18.0.5")}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.Watch(ctx)

	deadline := time.Now().Add(2 * time.Second)
	for !p.trusts(netip.MustParseAddr("172.18.0.5")) {
		if time.Now().After(deadline) {
			t.Fatal("proxy host was not resolved")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTrustedProxiesConcurrentUse(t *testing.T) {
	p := newTestProxies(t, "nginx")
	p.lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("172.18.0.5")}, nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.refresh(context.Background())
			if got := p.clientIP("172.18.0.5:80", []string{"198.51.100.7"}); got != "198.51.100.7" {
				t.Errorf("got %q", got)
			}
		}()
	}
	wg.Wait()
}

type countingLimiter map[string]int

func (l countingLimiter) Allow(_ context.Context, key string, limit int, _ time.Duration) (bool, error) {
	l[key]++
	return l[key] <= limit, nil
}

func TestRateLimitIgnoresSpoofedHeaders(t *testing.T) {
	limiter := countingLimiter{}
	router := gin.New()
	if err := newTestProxies(t, "10.0.0.2").Install(router); err != nil {
		t.Fatal(err)
	}
	router.GET("/", RateLimit(limiter, "auth-login", 1, time.Minute), func(c *gin.Context) { c.Status(http.StatusOK) })

	call := func(peer, forwarded string) int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = peer
		req.Header.Set("X-Forwarded-For", forwarded)
		req.Header.Set("X-Real-IP", forwarded)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	steps := []struct {
		peer, forwarded string
		want            int
	}{
		{"203.0.113.9:1", "1.1.1.1", http.StatusOK},
		{"203.0.113.9:2", "2.2.2.2", http.StatusTooManyRequests},
		{"10.0.0.2:1", "198.51.100.1", http.StatusOK},
		{"10.0.0.2:2", "198.51.100.2", http.StatusOK},
		{"10.0.0.2:3", "3.3.3.3, 198.51.100.1", http.StatusTooManyRequests},
	}
	for _, step := range steps {
		if got := call(step.peer, step.forwarded); got != step.want {
			t.Errorf("%s via %s: status=%d want %d", step.forwarded, step.peer, got, step.want)
		}
	}
}

func TestClientIPWithoutInstallUsesPeer(t *testing.T) {
	router := gin.New()
	router.GET("/", func(c *gin.Context) { c.String(http.StatusOK, ClientIP(c)) })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.9:1"
	req.Header.Set("X-Forwarded-For", "1.1.1.1")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Body.String() != "203.0.113.9" {
		t.Fatalf("got %q", rec.Body.String())
	}
}
