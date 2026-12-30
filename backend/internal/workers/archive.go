package workers

import (
	"context"
	"time"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/media/commands"
	"fenlow/backend/internal/storage/routing"

	"github.com/riverqueue/river"
)

type CreateArchive struct {
	river.WorkerDefaults[jobs.ArchiveArgs]
	Store   *repositories.Store
	Storage *routing.Router
}

func (w *CreateArchive) Timeout(_ *river.Job[jobs.ArchiveArgs]) time.Duration {
	return constants.MediaProcessingTimeout
}

func (w *CreateArchive) Work(ctx context.Context, job *river.Job[jobs.ArchiveArgs]) error {
	err := commands.ProcessArchive(ctx, w.Store, w.Storage, job.Args.WorkspaceID, job.Args.ArchiveID)
	if err != nil && job.Attempt >= job.MaxAttempts {
		_ = storagedbgen.New(w.Store.Pool).MarkArchiveFailed(ctx, storagedbgen.MarkArchiveFailedParams{
			WorkspaceID: job.Args.WorkspaceID, ID: job.Args.ArchiveID,
		})
	}
	return err
}
