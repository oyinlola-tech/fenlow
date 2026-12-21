package jobs

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type ProcessMediaArgs struct {
	WorkspaceID uuid.UUID `json:"workspaceId"`
	MediaID     uuid.UUID `json:"mediaId"`
}

func (ProcessMediaArgs) Kind() string { return "process_media" }

func EnqueueMedia(ctx context.Context, client *river.Client[pgx.Tx], tx pgx.Tx, workspaceID, mediaID uuid.UUID) error {
	_, err := client.InsertTx(ctx, tx, ProcessMediaArgs{WorkspaceID: workspaceID, MediaID: mediaID}, nil)
	return err
}

type MediaQueue struct {
	Client *river.Client[pgx.Tx]
}

func (q *MediaQueue) EnqueueMedia(ctx context.Context, tx pgx.Tx, workspaceID, mediaID uuid.UUID) error {
	return EnqueueMedia(ctx, q.Client, tx, workspaceID, mediaID)
}
