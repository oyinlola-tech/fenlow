package middleware

import (
	"net/http"
	"net/url"
	"strings"
)

func Origin(allowed string, staffOrigins ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			permitted := origin == strings.TrimRight(allowed, "/")
			if strings.HasPrefix(r.URL.Path, "/v1/admin/") {
				permitted = false
				for _, staffOrigin := range staffOrigins {
					if origin == staffOrigin {
						permitted = true
					}
				}
			}
			if referer := r.Header.Get("Referer"); referer != "" {
				parsed, err := url.Parse(referer)
				if err != nil || parsed.User != nil || parsed.Host == "" {
					http.Error(w, "referer denied", http.StatusForbidden)
					return
				}
				refOrigin := parsed.Scheme + "://" + parsed.Host
				refAllowed := refOrigin == strings.TrimRight(allowed, "/")
				if strings.HasPrefix(r.URL.Path, "/v1/admin/") {
					refAllowed = false
					for _, staffOrigin := range staffOrigins {
						if refOrigin == staffOrigin {
							refAllowed = true
						}
					}
				}
				if !refAllowed || (origin != "" && refOrigin != origin) {
					http.Error(w, "referer denied", http.StatusForbidden)
					return
				}
			}
			if origin != "" && !permitted {
				http.Error(w, "origin denied", http.StatusForbidden)
				return
			}
			if origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Fenlow-Client, X-Fenlow-App-Version, X-Fenlow-Platform, X-Fenlow-Request-ID, X-Fenlow-Device-ID, X-Fenlow-Attestation")
				w.Header().Set("Access-Control-Expose-Headers", "X-Fenlow-Request-ID")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead && origin == "" {
				if _, err := r.Cookie("fenlow_session"); err == nil {
					http.Error(w, "origin required", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
