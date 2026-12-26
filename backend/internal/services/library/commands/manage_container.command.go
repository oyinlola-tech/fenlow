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
	"fenlow/backend/internal/validators"
)

func RenameContainer(ctx context.Context, store *repositories.Store, workspaceID, actorID, id uuid.UUID, kind enums.LibraryKind, name string) (librarydbgen.LibraryContainer, error) {
	var result librarydbgen.LibraryContainer
	if !kind.Valid() {
		return result, appErrors.ErrInvalid
	}
	name, err := validators.Name(name)
	if err != nil {
		return result, err
	}
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.LockForManagement(ctx, q, workspaceID, actorID); err != nil {
			return err
		}
		var err error
		result, err = librarydbgen.New(tx).RenameLibraryContainer(ctx, librarydbgen.RenameLibraryContainerParams{
			WorkspaceID: workspaceID, ID: id, Kind: string(kind), Name: name,
		})
		if err != nil {
			return containerError(err)
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "library.container_renamed"})
	})
	return result, err
}

func DeleteContainer(ctx context.Context, store *repositories.Store, workspaceID, actorID, id uuid.UUID, kind enums.LibraryKind) error {
	if !kind.Valid() {
		return appErrors.ErrInvalid
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.LockForManagement(ctx, q, workspaceID, actorID); err != nil {
			return err
		}
		count, err := librarydbgen.New(tx).DeleteLibraryContainer(ctx, librarydbgen.DeleteLibraryContainerParams{
			WorkspaceID: workspaceID, ID: id, Kind: string(kind),
		})
		if err != nil {
			return err
		}
		if count == 0 {
			return appErrors.ErrNotFound
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "library.container_deleted"})
	})
}
