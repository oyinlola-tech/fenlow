package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/librarydbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/validators"
)

func CreateContainer(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID, kind enums.LibraryKind, name string) (librarydbgen.LibraryContainer, error) {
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
		result, err = librarydbgen.New(tx).CreateLibraryContainer(ctx, librarydbgen.CreateLibraryContainerParams{
			WorkspaceID: workspaceID, Kind: string(kind), Name: name, CreatedBy: actorID,
		})
		if err != nil {
			return containerError(err)
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "library.container_created"})
	})
	return result, err
}

func containerError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return appErrors.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return appErrors.ErrConflict
	}
	return err
}
