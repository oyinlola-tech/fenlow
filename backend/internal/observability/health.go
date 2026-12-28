package observability

import (
	"context"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

type DatabaseHealth interface {
	Ping(context.Context) error
}

type CacheHealth interface {
	Ping(context.Context) *redis.StatusCmd
}

func Readiness(database DatabaseHealth, cache CacheHealth) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		if database == nil || cache == nil || database.Ping(ctx) != nil || cache.Ping(ctx).Err() != nil {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}
