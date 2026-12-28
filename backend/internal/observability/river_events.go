package observability

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
)

func ObserveRiverEvents(ctx context.Context, events <-chan *river.Event) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			if event == nil || event.Job == nil {
				continue
			}
			var duration time.Duration
			if event.JobStats != nil {
				duration = event.JobStats.RunDuration
			}
			Default.ObserveJob(event.Job.Kind, string(event.Kind), duration)
			if event.Kind == river.EventKindJobFailed {
				slog.Warn("worker job attempt failed", "job_id", event.Job.ID, "kind", event.Job.Kind,
					"attempt", event.Job.Attempt, "max_attempts", event.Job.MaxAttempts)
			}
		}
	}
}
