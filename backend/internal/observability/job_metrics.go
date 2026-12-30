package observability

import (
	"fmt"
	"io"
	"strconv"
	"time"
)

type jobKey struct {
	kind    string
	outcome string
}

type jobSeries struct {
	count   uint64
	seconds float64
}

func (r *Registry) ObserveJob(kind, outcome string, duration time.Duration) {
	key := jobKey{kind: kind, outcome: outcome}
	r.mu.Lock()
	defer r.mu.Unlock()
	series := r.jobs[key]
	if series == nil {
		series = &jobSeries{}
		r.jobs[key] = series
	}
	series.count++
	series.seconds += duration.Seconds()
}

func (r *Registry) writeJobMetrics(w io.Writer) {
	r.mu.Lock()
	snapshot := make(map[jobKey]jobSeries, len(r.jobs))
	for key, series := range r.jobs {
		snapshot[key] = *series
	}
	r.mu.Unlock()
	_, _ = fmt.Fprintln(w, "# TYPE fenlow_job_attempts_total counter")
	_, _ = fmt.Fprintln(w, "# TYPE fenlow_job_run_seconds_total counter")
	for key, series := range snapshot {
		labels := "kind=" + strconv.Quote(key.kind) + ",outcome=" + strconv.Quote(key.outcome)
		_, _ = fmt.Fprintf(w, "fenlow_job_attempts_total{%s} %d\n", labels, series.count)
		_, _ = fmt.Fprintf(w, "fenlow_job_run_seconds_total{%s} %g\n", labels, series.seconds)
	}
}
