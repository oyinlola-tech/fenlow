package workers

import (
	"context"
	"time"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/media/commands"
	"fenlow/backend/internal/storage/routing"

	"github.com/riverqueue/river"
)

type ProcessMedia struct {
	river.WorkerDefaults[jobs.ProcessMediaArgs]
	Store   *repositories.Store
	Storage *routing.Router
}

func (w *ProcessMedia) Timeout(_ *river.Job[jobs.ProcessMediaArgs]) time.Duration {
	return constants.MediaProcessingTimeout
}

func (w *ProcessMedia) Work(ctx context.Context, job *river.Job[jobs.ProcessMediaArgs]) error {
	return commands.ProcessMedia(ctx, w.Store, w.Storage, job.Args.WorkspaceID, job.Args.MediaID)
}
