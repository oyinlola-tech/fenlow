package jobs

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type ArchiveArgs struct {
	WorkspaceID uuid.UUID `json:"workspaceId"`
	ArchiveID   uuid.UUID `json:"archiveId"`
}

func (ArchiveArgs) Kind() string { return "create_media_archive" }

type ArchiveQueue struct {
	Client *river.Client[pgx.Tx]
}

func (q *ArchiveQueue) EnqueueArchive(ctx context.Context, tx pgx.Tx, workspaceID, archiveID uuid.UUID) error {
	_, err := q.Client.InsertTx(ctx, tx, ArchiveArgs{WorkspaceID: workspaceID, ArchiveID: archiveID}, nil)
	return err
}
