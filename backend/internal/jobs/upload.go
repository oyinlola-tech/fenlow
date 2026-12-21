package jobs

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type VerifyUploadArgs struct {
	WorkspaceID   uuid.UUID `json:"workspaceId"`
	ReservationID uuid.UUID `json:"reservationId"`
}

func (VerifyUploadArgs) Kind() string { return "verify_upload" }

type UploadQueue struct {
	Client *river.Client[pgx.Tx]
}

func (q *UploadQueue) EnqueueVerification(ctx context.Context, tx pgx.Tx, workspaceID, id uuid.UUID) error {
	_, err := q.Client.InsertTx(ctx, tx, VerifyUploadArgs{WorkspaceID: workspaceID, ReservationID: id}, nil)
	return err
}
