package middleware

import (
	"context"
	"encoding/hex"
	"net"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/requestmeta"
)

var increment = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then redis.call('EXPIRE', KEYS[1], ARGV[1]) end
return count
`)

func RateLimit(client *redis.Client, max int64, period time.Duration) func(http.Handler) http.Handler {
	return rateLimit(client, max, period, "general", nil)
}

func SignupRateLimit(client *redis.Client, max int64, period time.Duration, onLimit func(context.Context) error) func(http.Handler) http.Handler {
	return rateLimit(client, max, period, "signup", onLimit)
}

func rateLimit(client *redis.Client, max int64, period time.Duration, scope string, onLimit func(context.Context) error) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			key := "fenlow:rate:" + scope + ":" + hex.EncodeToString(lib.TokenHash(host))
			count, err := increment.Run(r.Context(), client, []string{key}, int64(period.Seconds())).Int64()
			if err != nil {
				if meta := requestmeta.From(r.Context()); meta != nil {
					meta.RateLimit = "unavailable"
				}
				http.Error(w, "service unavailable", http.StatusServiceUnavailable)
				return
			}
			if count > max {
				if meta := requestmeta.From(r.Context()); meta != nil {
					meta.RateLimit, meta.Decision = "limited", "rate_limited"
				}
				if count == max+1 && onLimit != nil {
					_ = onLimit(r.Context())
				}
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			if meta := requestmeta.From(r.Context()); meta != nil {
				meta.RateLimit = "passed"
			}
			next.ServeHTTP(w, r)
		})
	}
}
