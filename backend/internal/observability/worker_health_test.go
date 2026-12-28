package observability

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/redis/go-redis/v9"
)

type testWorkerCache struct {
	count int64
	err   error
}

func (c testWorkerCache) Exists(context.Context, ...string) *redis.IntCmd {
	return redis.NewIntResult(c.count, c.err)
}

func TestWorkerReadiness(t *testing.T) {
	for _, tc := range []struct {
		cache testWorkerCache
		want  int
	}{
		{testWorkerCache{count: 1}, http.StatusOK},
		{testWorkerCache{}, http.StatusServiceUnavailable},
		{testWorkerCache{err: errors.New("cache unavailable")}, http.StatusServiceUnavailable},
	} {
		response := httptest.NewRecorder()
		WorkerReadiness(tc.cache).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/ready/worker", nil))
		if response.Code != tc.want {
			t.Fatalf("status: %d, expected %d", response.Code, tc.want)
		}
	}
}
