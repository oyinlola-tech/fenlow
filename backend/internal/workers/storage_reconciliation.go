package workers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/riverqueue/river"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/providers/s3"
	"fenlow/backend/internal/storage/routing"
)

type StorageReconciliation struct {
	river.WorkerDefaults[jobs.StorageReconciliationArgs]
	Store   *repositories.Store
	Storage *routing.Router
}

func ReconciliationSchedule() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(constants.StorageReconciliationInterval), func() (river.JobArgs, *river.InsertOpts) {
		return jobs.StorageReconciliationArgs{}, nil
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

func (w *StorageReconciliation) Timeout(_ *river.Job[jobs.StorageReconciliationArgs]) time.Duration {
	return constants.StorageReconciliationTimeout
}

func objectReconciliationOutcome(size, expected int64, err error) string {
	if err != nil {
		var status s3.StatusError
		if errors.As(err, &status) && int(status) == http.StatusNotFound {
			return constants.StorageMissing
		}
		return constants.StorageUnavailable
	}
	if size != expected {
		return constants.StorageSizeMismatch
	}
	return constants.StorageMatched
}

func (w *StorageReconciliation) Work(ctx context.Context, _ *river.Job[jobs.StorageReconciliationArgs]) error {
	now := time.Now().UTC()
	queries := storagedbgen.New(w.Store.Pool)
	candidates, err := queries.ListStorageReconciliationCandidates(ctx, storagedbgen.ListStorageReconciliationCandidatesParams{
		RetryBefore:   now.Add(-constants.StorageReconciliationInterval),
		RecheckBefore: now.Add(-constants.StorageRecheckInterval),
	})
	if err != nil {
		return err
	}
	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return err
		}
		request, cancel := context.WithTimeout(ctx, constants.StorageRequestTimeout)
		client, err := w.Storage.For(enums.StorageProvider(candidate.Provider), candidate.Bucket)
		var size int64 = -1
		if err == nil {
			size, err = client.ObjectSize(request, candidate.ObjectKey)
		}
		cancel()
		outcome := objectReconciliationOutcome(size, candidate.SizeBytes, err)
		if err != nil {
			size = -1
		}
		if err := queries.RecordStorageReconciliation(ctx, storagedbgen.RecordStorageReconciliationParams{
			ReservationID: candidate.ID, CheckedAt: time.Now().UTC(), Outcome: outcome, ObservedBytes: size,
		}); err != nil {
			return err
		}
		if outcome != constants.StorageMatched {
			slog.Warn("storage reconciliation discrepancy", "reservation", candidate.ID, "workspace", candidate.WorkspaceID, "outcome", outcome)
		}
	}
	return nil
}
