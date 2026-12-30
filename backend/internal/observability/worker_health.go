package observability

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

const workerHeartbeatKey = "fenlow:workers:heartbeat"
const workerHeartbeatInterval = 10 * time.Second
const workerHeartbeatExpiry = 30 * time.Second

type WorkerHealthCache interface {
	Exists(context.Context, ...string) *redis.IntCmd
}

func RunWorkerHeartbeat(ctx context.Context, cache *redis.Client) {
	ticker := time.NewTicker(workerHeartbeatInterval)
	defer ticker.Stop()
	for {
		beat, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := cache.Set(beat, workerHeartbeatKey, "alive", workerHeartbeatExpiry).Err()
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("worker heartbeat unavailable")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func WorkerReadiness(cache WorkerHealthCache) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		if cache == nil {
			http.Error(w, "worker unavailable", http.StatusServiceUnavailable)
			return
		}
		count, err := cache.Exists(ctx, workerHeartbeatKey).Result()
		if err != nil || count == 0 {
			http.Error(w, "worker unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}
