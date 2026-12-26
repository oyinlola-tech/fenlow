package commands

import (
	"context"
	"fmt"
	"time"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage/routing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ArchiveQueue interface {
	EnqueueArchive(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) error
}

func CreateArchive(ctx context.Context, store *repositories.Store, router *routing.Router, queue ArchiveQueue, workspaceID, actorID uuid.UUID, files []uuid.UUID) (uuid.UUID, error) {
	if router == nil || queue == nil {
		return uuid.Nil, appErrors.ErrUnavailable
	}
	if len(files) == 0 || len(files) > constants.MaxArchiveFiles {
		return uuid.Nil, appErrors.ErrInvalid
	}
	id := uuid.New()
	provider, client := router.Primary()
	err := store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspaceID, actorID, false); err != nil {
			return err
		}
		queries := storagedbgen.New(tx)
		active, err := queries.CountActiveArchives(ctx, workspaceID)
		if err != nil {
			return err
		}
		if active >= constants.MaxActiveArchives {
			return appErrors.ErrLimitReached
		}
		seen := make(map[uuid.UUID]bool)
		var total int64
		for _, file := range files {
			if file == uuid.Nil || seen[file] {
				return appErrors.ErrInvalid
			}
			seen[file] = true
			media, err := queries.GetMediaFile(ctx, storagedbgen.GetMediaFileParams{WorkspaceID: workspaceID, ID: file})
			if err != nil {
				return err
			}
			if media.SizeBytes > constants.MaxArchiveBytes-total {
				return appErrors.ErrLimitReached
			}
			total += media.SizeBytes
		}
		if err := queries.CreateMediaArchive(ctx, storagedbgen.CreateMediaArchiveParams{
			ID: id, WorkspaceID: workspaceID, CreatedBy: actorID, Provider: string(provider),
			Bucket: client.Bucket(), ObjectKey: fmt.Sprintf("archives/%s/%s", workspaceID, id),
			ExpiresAt: time.Now().UTC().Add(constants.ArchiveLifetime),
		}); err != nil {
			return err
		}
		for _, file := range files {
			if err := queries.AddArchiveFile(ctx, storagedbgen.AddArchiveFileParams{ArchiveID: id, MediaFileID: file}); err != nil {
				return err
			}
		}
		if err := queue.EnqueueArchive(ctx, tx, workspaceID, id); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "archive.created"})
	})
	return id, err
}
