package node

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func (n *Node) SetTrustedProxies(cidrs string) error {
	var proxies []netip.Prefix
	for _, raw := range strings.Split(cidrs, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(raw)
		if err != nil {
			return fmt.Errorf("invalid trusted proxy CIDR %q: %w", raw, err)
		}
		proxies = append(proxies, prefix.Masked())
	}
	n.trustedProxies = proxies
	return nil
}

func (n *Node) isTrustedProxy(ip netip.Addr) bool {
	for _, prefix := range n.trustedProxies {
		if prefix.Contains(ip.Unmap()) {
			return true
		}
	}
	return false
}

func (n *Node) clientIP(r *http.Request) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}, false
	}
	remote, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	remote = remote.Unmap()
	if !n.isTrustedProxy(remote) {
		return remote, true
	}
	// Header.Get reads only the first field. Some gateways append a second
	// X-Forwarded-For field, leaving a caller-supplied first field intact.
	// Walk every field from the right so that the gateway's appended hop wins.
	forwarded := r.Header.Values("X-Forwarded-For")
	length := 0
	for _, field := range forwarded {
		length += len(field)
	}
	if length > 1024 {
		return remote, true
	}
	for h := len(forwarded) - 1; h >= 0; h-- {
		parts := strings.Split(forwarded[h], ",")
		for i := len(parts) - 1; i >= 0; i-- {
			ip, parseErr := netip.ParseAddr(strings.TrimSpace(parts[i]))
			if parseErr != nil {
				return remote, true
			}
			ip = ip.Unmap()
			if !n.isTrustedProxy(ip) {
				return ip, true
			}
		}
	}
	return remote, true
}
