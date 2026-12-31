package middleware

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

const (
	clientIPKey     = "client_ip"
	forwardedForKey = "X-Forwarded-For"
	// Compose assigns proxy addresses dynamically, so resolved hosts are refreshed often.
	proxyRefreshInterval = 5 * time.Second
	proxyResolveTimeout  = 2 * time.Second
)

var proxyHostPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)

// TrustedProxies decides which peers may report the client address in X-Forwarded-For.
type TrustedProxies struct {
	prefixes []netip.Prefix
	hosts    []string
	log      zerolog.Logger

	lookup   func(ctx context.Context, network, host string) ([]netip.Addr, error)
	resolved atomic.Pointer[map[netip.Addr]struct{}]
}

// NewTrustedProxies accepts IPs, CIDR ranges, and hostnames. An empty list or
// "none" trusts no proxy, so the client address is always the TCP peer.
func NewTrustedProxies(entries []string, log zerolog.Logger) (*TrustedProxies, error) {
	p := &TrustedProxies{
		log:    log,
		lookup: net.DefaultResolver.LookupNetIP,
	}
	if len(entries) == 1 && strings.EqualFold(entries[0], "none") {
		return p, nil
	}
	for _, entry := range entries {
		if err := p.add(entry); err != nil {
			return nil, fmt.Errorf("invalid trusted proxy %q: %w", entry, err)
		}
	}
	return p, nil
}

func (p *TrustedProxies) add(entry string) error {
	if strings.Contains(entry, "/") {
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			return err
		}
		if prefix.Addr().Is4In6() {
			return fmt.Errorf("use plain IPv4 notation")
		}
		if prefix.Bits() == 0 {
			return fmt.Errorf("trusting every address is not allowed")
		}
		p.prefixes = append(p.prefixes, prefix.Masked())
		return nil
	}
	if addr, err := netip.ParseAddr(entry); err == nil {
		if addr.Zone() != "" || addr.Unmap().IsUnspecified() {
			return fmt.Errorf("address is not allowed")
		}
		addr = addr.Unmap()
		p.prefixes = append(p.prefixes, netip.PrefixFrom(addr, addr.BitLen()))
		return nil
	}
	host := strings.ToLower(entry)
	if !isProxyHost(host) {
		return fmt.Errorf("expected an IP, CIDR range, or hostname")
	}
	p.hosts = append(p.hosts, host)
	return nil
}

func isProxyHost(host string) bool {
	if len(host) > 253 || host == "none" || !proxyHostPattern.MatchString(host) {
		return false
	}
	// A numeric last label is a mistyped IP such as 10.0.0.256.
	last := host[strings.LastIndex(host, ".")+1:]
	return strings.Trim(last, "0123456789") != ""
}

// Watch keeps hostname entries resolved in the background until ctx ends, so a
// slow lookup never delays requests. Nginx may start after the backend.
func (p *TrustedProxies) Watch(ctx context.Context) {
	if len(p.hosts) == 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(proxyRefreshInterval)
		defer ticker.Stop()
		for {
			p.refresh(ctx)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

// Install makes ClientIP authoritative and turns off Gin's own header handling.
func (p *TrustedProxies) Install(router *gin.Engine) error {
	if err := router.SetTrustedProxies(nil); err != nil {
		return err
	}
	router.TrustedPlatform = ""
	router.ForwardedByClientIP = false
	router.Use(func(c *gin.Context) {
		c.Set(clientIPKey, p.clientIP(c.Request.RemoteAddr, c.Request.Header.Values(forwardedForKey)))
		c.Next()
	})
	return nil
}

// ClientIP returns the address resolved by TrustedProxies, or the TCP peer when
// it is not installed.
func ClientIP(c *gin.Context) string {
	if ip := c.GetString(clientIPKey); ip != "" {
		return ip
	}
	if peer, ok := parsePeer(c.Request.RemoteAddr); ok {
		return peer.String()
	}
	return ""
}

func parsePeer(remoteAddr string) (netip.Addr, bool) {
	peer, err := netip.ParseAddrPort(remoteAddr)
	if err != nil {
		return netip.Addr{}, false
	}
	return peer.Addr().Unmap().WithZone(""), true
}

func (p *TrustedProxies) clientIP(remoteAddr string, forwarded []string) string {
	client, ok := parsePeer(remoteAddr)
	if !ok {
		return ""
	}
	if len(forwarded) == 0 || !p.trusts(client) {
		return client.String()
	}

	// Each proxy appends the address it saw, so only entries right of the first
	// untrusted hop are reliable. Joining keeps every header line in order.
	hops := strings.Split(strings.Join(forwarded, ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		hop, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil || hop.Zone() != "" {
			// Keep the last verified hop; anything further left is unverifiable.
			break
		}
		client = hop.Unmap()
		if !p.trusts(client) {
			break
		}
	}
	return client.String()
}

func (p *TrustedProxies) trusts(addr netip.Addr) bool {
	for _, prefix := range p.prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	resolved := p.resolved.Load()
	if resolved == nil {
		return false
	}
	_, known := (*resolved)[addr]
	return known
}

// refresh drops trust for any host that fails to resolve.
func (p *TrustedProxies) refresh(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, proxyResolveTimeout)
	defer cancel()

	resolved := make(map[netip.Addr]struct{})
	for _, host := range p.hosts {
		addrs, err := p.lookup(ctx, "ip", host)
		if err != nil {
			p.log.Debug().Err(err).Str("proxy_host", host).Msg("trusted proxy lookup failed")
			continue
		}
		for _, addr := range addrs {
			addr = addr.Unmap().WithZone("")
			// Hostnames are for in-cluster proxies; public proxies need an explicit IP.
			if addr.IsPrivate() || addr.IsLoopback() {
				resolved[addr] = struct{}{}
			}
		}
	}
	p.resolved.Store(&resolved)
}
