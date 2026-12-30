package workers

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/uploads/commands"
	"fenlow/backend/internal/storage/routing"
)

type VerifyUpload struct {
	river.WorkerDefaults[jobs.VerifyUploadArgs]
	Store      *repositories.Store
	Storage    *routing.Router
	MediaQueue *jobs.MediaQueue
	Scanner    commands.MalwareScanner
}

func (w *VerifyUpload) Timeout(_ *river.Job[jobs.VerifyUploadArgs]) time.Duration {
	return 2 * time.Hour
}

func (w *VerifyUpload) Work(ctx context.Context, job *river.Job[jobs.VerifyUploadArgs]) error {
	return commands.VerifyUpload(ctx, w.Store, w.Storage, job.Args.WorkspaceID, job.Args.ReservationID, w.Scanner, w.MediaQueue)
}
