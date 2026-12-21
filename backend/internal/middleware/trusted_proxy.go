package middleware

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func TrustedProxies(prefixes []netip.Prefix) func(http.Handler) http.Handler {
	trusted := func(addr netip.Addr) bool {
		for _, prefix := range prefixes {
			if prefix.Contains(addr.Unmap()) {
				return true
			}
		}
		return false
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			peer, err := netip.ParseAddr(host)
			if err != nil || !trusted(peer) {
				next.ServeHTTP(w, r)
				return
			}
			parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
			if len(parts) > 32 {
				next.ServeHTTP(w, r)
				return
			}
			client := peer
			for i := len(parts) - 1; i >= 0 && trusted(client); i-- {
				addr, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
				if err != nil {
					next.ServeHTTP(w, r)
					return
				}
				client = addr
			}
			copy := r.Clone(r.Context())
			copy.RemoteAddr = net.JoinHostPort(client.Unmap().String(), "0")
			next.ServeHTTP(w, copy)
		})
	}
}
