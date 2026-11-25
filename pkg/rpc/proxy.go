package rpc

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/valyala/fasthttp"
)

type trustedProxyRules []netip.Prefix

func compileTrustedProxies(rules []string) (trustedProxyRules, error) {
	result := make(trustedProxyRules, 0, len(rules))
	for _, rule := range rules {
		value := strings.TrimSpace(rule)
		if strings.Contains(value, "/") {
			prefix, err := netip.ParsePrefix(value)
			if err != nil || prefix.Addr().Is4In6() {
				return nil, fmt.Errorf("invalid trusted proxy CIDR: %q", rule)
			}
			result = append(result, prefix.Masked())
		} else {
			addr, valid := proxyIP(value)
			if !valid {
				return nil, fmt.Errorf("invalid trusted proxy address: %q", rule)
			}
			result = append(result, netip.PrefixFrom(addr, addr.BitLen()))
		}
	}
	return result, nil
}

func proxyIP(value string) (netip.Addr, bool) {
	ip, err := netip.ParseAddr(strings.TrimSpace(value))
	return ip.Unmap(), err == nil && ip.Zone() == ""
}

func (rules trustedProxyRules) contains(ip netip.Addr) bool {
	for _, prefix := range rules {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}

func clientIP(req *fasthttp.RequestCtx, trust bool, rules trustedProxyRules) string {
	if req == nil {
		return "unknown"
	}
	peer, valid := netip.AddrFromSlice(req.RemoteIP())
	if !valid || peer.IsUnspecified() {
		return "unknown"
	}
	peer = peer.Unmap()
	if !trust || !rules.contains(peer) {
		return peer.String()
	}
	forwarded := req.Request.Header.PeekAll("X-Forwarded-For")
	if len(forwarded) > 0 {
		parts := make([]string, 0, len(forwarded))
		length := 0
		for _, value := range forwarded {
			length += len(value) + 1
			if length > 4097 {
				return "unknown"
			}
			parts = append(parts, string(value))
		}
		hops := strings.Split(strings.Join(parts, ","), ",")
		if len(hops) > 64 {
			return "unknown"
		}
		current := peer
		for index := len(hops) - 1; index >= 0 && rules.contains(current); index-- {
			next, valid := proxyIP(hops[index])
			if !valid {
				return "unknown"
			}
			current = next
		}
		return current.String()
	}
	if real := req.Request.Header.PeekAll("X-Real-IP"); len(real) > 0 {
		if len(real) != 1 {
			return "unknown"
		}
		ip, valid := proxyIP(string(real[0]))
		if !valid {
			return "unknown"
		}
		return ip.String()
	}
	return peer.String()
}

func (app *CoreRPC) clientIP(req *fasthttp.RequestCtx) string {
	return clientIP(req, app.config.TrustProxy, app.proxyRules)
}
