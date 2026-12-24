package workers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/riverqueue/river"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"
)

type Maintenance struct {
	river.WorkerDefaults[jobs.MaintenanceArgs]
	Store     *repositories.Store
	Storage   *routing.Router
	Retention time.Duration
}

func MaintenanceSchedules(storageEnabled bool) []*river.PeriodicJob {
	tasks := []jobs.MaintenanceTask{jobs.TrialMaintenance, jobs.AuditRetention}
	if storageEnabled {
		tasks = append(tasks, jobs.StorageCleanup, jobs.ArchiveCleanup)
	}
	var schedules []*river.PeriodicJob
	for _, task := range tasks {
		interval := constants.MaintenanceInterval
		if task == jobs.AuditRetention {
			interval = constants.AuditCleanupInterval
		}
		schedules = append(schedules, maintenanceSchedule(task, interval))
	}
	return schedules
}

func maintenanceSchedule(task jobs.MaintenanceTask, interval time.Duration) *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(interval), func() (river.JobArgs, *river.InsertOpts) {
		return jobs.MaintenanceArgs{Task: task}, nil
	}, &river.PeriodicJobOpts{ID: string(task), RunOnStart: true})
}

func (w *Maintenance) Work(ctx context.Context, job *river.Job[jobs.MaintenanceArgs]) error {
	switch job.Args.Task {
	case jobs.TrialMaintenance:
		return maintainTrials(ctx, w.Store)
	case jobs.AuditRetention:
		_, err := w.Store.Pool.Exec(ctx, `DELETE FROM request_audit WHERE id IN (
			SELECT id FROM request_audit WHERE started_at < $1 ORDER BY started_at LIMIT 10000
		)`, time.Now().UTC().Add(-w.Retention))
		return err
	case jobs.StorageCleanup:
		if w.Storage == nil {
			return errors.New("storage cleanup requires storage")
		}
		return cleanupBatch(ctx, w.Store, w.Storage)
	case jobs.ArchiveCleanup:
		if w.Storage == nil {
			return errors.New("archive cleanup requires storage")
		}
		return cleanupArchives(ctx, w.Store, w.Storage)
	default:
		return fmt.Errorf("unknown maintenance task %q", job.Args.Task)
	}
}
