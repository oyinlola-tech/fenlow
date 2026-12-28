package observability

import (
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"
)

var durationBounds = [...]time.Duration{
	5 * time.Millisecond, 25 * time.Millisecond, 100 * time.Millisecond,
	500 * time.Millisecond, time.Second, 5 * time.Second, 30 * time.Second,
}

type requestKey struct {
	route  string
	method string
	status int
}

type requestSeries struct {
	count   uint64
	seconds float64
	buckets [len(durationBounds)]uint64
}

type Registry struct {
	mu       sync.Mutex
	requests map[requestKey]*requestSeries
	jobs     map[jobKey]*jobSeries
}

var Default = NewRegistry()

func NewRegistry() *Registry {
	return &Registry{requests: make(map[requestKey]*requestSeries), jobs: make(map[jobKey]*jobSeries)}
}

func (r *Registry) ObserveRequest(route, method string, status int, duration time.Duration) {
	switch method {
	case "GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS":
	default:
		method = "OTHER"
	}
	if route == "" {
		route = "unmatched"
	}
	if status < 100 || status > 599 {
		status = 0
	}
	key := requestKey{route: route, method: method, status: status}
	r.mu.Lock()
	defer r.mu.Unlock()
	series := r.requests[key]
	if series == nil {
		series = &requestSeries{}
		r.requests[key] = series
	}
	series.count++
	series.seconds += duration.Seconds()
	for i, bound := range durationBounds {
		if duration <= bound {
			series.buckets[i]++
		}
	}
}

func (r *Registry) WritePrometheus(w io.Writer) {
	r.mu.Lock()
	snapshot := make(map[requestKey]requestSeries, len(r.requests))
	for key, series := range r.requests {
		snapshot[key] = *series
	}
	r.mu.Unlock()
	_, _ = fmt.Fprintln(w, "# TYPE fenlow_http_requests_total counter")
	_, _ = fmt.Fprintln(w, "# TYPE fenlow_http_request_duration_seconds histogram")
	r.writeJobMetrics(w)
	for key, series := range snapshot {
		labels := "route=" + strconv.Quote(key.route) + ",method=" + strconv.Quote(key.method) + ",status=" + strconv.Quote(strconv.Itoa(key.status))
		_, _ = fmt.Fprintf(w, "fenlow_http_requests_total{%s} %d\n", labels, series.count)
		for i, bound := range durationBounds {
			_, _ = fmt.Fprintf(w, "fenlow_http_request_duration_seconds_bucket{%s,le=%q} %d\n", labels, strconv.FormatFloat(bound.Seconds(), 'g', -1, 64), series.buckets[i])
		}
		_, _ = fmt.Fprintf(w, "fenlow_http_request_duration_seconds_bucket{%s,le=\"+Inf\"} %d\n", labels, series.count)
		_, _ = fmt.Fprintf(w, "fenlow_http_request_duration_seconds_sum{%s} %g\n", labels, series.seconds)
		_, _ = fmt.Fprintf(w, "fenlow_http_request_duration_seconds_count{%s} %d\n", labels, series.count)
	}
}
