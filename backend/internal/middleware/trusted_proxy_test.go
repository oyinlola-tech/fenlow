package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestTrustedProxyAddress(t *testing.T) {
	prefixes := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	for _, tc := range []struct{ peer, forwarded, expected string }{
		{"10.0.0.1:1234", "192.0.2.1, 10.0.0.2", "192.0.2.1:0"},
		{"192.0.2.2:1234", "192.0.2.1", "192.0.2.2:1234"},
		{"10.0.0.1:1234", "invalid", "10.0.0.1:1234"},
		{"10.0.0.1:1234", "198.51.100.1, 192.0.2.2", "192.0.2.2:0"},
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = tc.peer
		req.Header.Set("X-Forwarded-For", tc.forwarded)
		handler := TrustedProxies(prefixes)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			if r.RemoteAddr != tc.expected {
				t.Errorf("got %s want %s", r.RemoteAddr, tc.expected)
			}
		}))
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
}
