package observability

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type testDatabase struct{ err error }

func (d testDatabase) Ping(context.Context) error { return d.err }

type testCache struct{ err error }

func (c testCache) Ping(context.Context) *redis.StatusCmd {
	return redis.NewStatusResult("PONG", c.err)
}

func TestReadiness(t *testing.T) {
	for _, tc := range []struct {
		db, cache error
		status    int
	}{
		{nil, nil, http.StatusOK},
		{errors.New("database unavailable"), nil, http.StatusServiceUnavailable},
		{nil, errors.New("cache unavailable"), http.StatusServiceUnavailable},
	} {
		response := httptest.NewRecorder()
		Readiness(testDatabase{tc.db}, testCache{tc.cache}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/ready", nil))
		if response.Code != tc.status {
			t.Fatalf("status: %d, expected %d", response.Code, tc.status)
		}
	}
}

func TestMetricsAccessAndBuckets(t *testing.T) {
	registry := NewRegistry()
	registry.ObserveRequest("/v1/workspaces/{id}", "GET", 200, 20*time.Millisecond)
	registry.ObserveRequest("/v1/workspaces/{id}", "GET", 200, time.Second)
	handler := MetricsHandler("secret", registry)
	for _, token := range []string{"", "Bearer wrong", "Bearer secret"} {
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		req.Header.Set("Authorization", token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if token != "Bearer secret" {
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("unauthorized response: %d", response.Code)
			}
			continue
		}
		body := response.Body.String()
		if response.Code != http.StatusOK || !strings.Contains(body, "fenlow_http_requests_total{route=\"/v1/workspaces/{id}\",method=\"GET\",status=\"200\"} 2") ||
			!strings.Contains(body, "le=\"+Inf\"} 2") {
			t.Fatalf("unexpected metrics: %s", body)
		}
	}
}
