package queries

import (
	"context"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/librarydbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

func ListContainers(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID, kind enums.LibraryKind) ([]librarydbgen.LibraryContainer, error) {
	if !kind.Valid() {
		return nil, appErrors.ErrInvalid
	}
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return nil, err
	}
	return librarydbgen.New(store.Pool).ListLibraryContainers(ctx, librarydbgen.ListLibraryContainersParams{
		WorkspaceID: workspaceID, Kind: string(kind),
	})
}

func ContainerFiles(ctx context.Context, store *repositories.Store, workspaceID, actorID, containerID uuid.UUID, kind enums.LibraryKind) ([]uuid.UUID, error) {
	if !kind.Valid() {
		return nil, appErrors.ErrInvalid
	}
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return nil, err
	}
	return librarydbgen.New(store.Pool).ListLibraryFiles(ctx, librarydbgen.ListLibraryFilesParams{
		WorkspaceID: workspaceID, ContainerID: containerID, Kind: string(kind),
	})
}
