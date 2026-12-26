package middleware

import (
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

func AuthRateLimit(client *redis.Client, attempts int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		limited := rateLimit(client, attempts, time.Minute, "auth_challenge", nil)(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := authActions[r.URL.Path]; ok && r.Method == http.MethodPost {
				limited.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
