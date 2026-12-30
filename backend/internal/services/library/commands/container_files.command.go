package commands

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/librarydbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

func SetContainerFile(ctx context.Context, store *repositories.Store, workspaceID, actorID, containerID, fileID uuid.UUID, kind enums.LibraryKind, attach bool) error {
	if !kind.Valid() {
		return appErrors.ErrInvalid
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.LockForManagement(ctx, q, workspaceID, actorID); err != nil {
			return err
		}
		library := librarydbgen.New(tx)
		var count int64
		var err error
		action := "library.file_detached"
		if attach {
			action = "library.file_attached"
			count, err = library.AttachLibraryFile(ctx, librarydbgen.AttachLibraryFileParams{
				WorkspaceID: workspaceID, ContainerID: containerID, FileID: fileID, Kind: string(kind),
			})
		} else {
			count, err = library.DetachLibraryFile(ctx, librarydbgen.DetachLibraryFileParams{
				WorkspaceID: workspaceID, ContainerID: containerID, MediaFileID: fileID, Kind: string(kind),
			})
		}
		if err != nil {
			return err
		}
		if count == 0 {
			if attach {
				return appErrors.ErrConflict
			}
			return appErrors.ErrNotFound
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: action})
	})
}
