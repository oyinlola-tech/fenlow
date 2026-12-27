package queries

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage/routing"
)

func ListMedia(ctx context.Context, store *repositories.Store, workspaceID, actorID, before uuid.UUID) ([]storagedbgen.MediaFile, error) {
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return nil, err
	}
	storage := storagedbgen.New(store.Pool)
	if before == uuid.Nil {
		return storage.ListMediaFiles(ctx, workspaceID)
	}
	if _, err := storage.GetMediaFile(ctx, storagedbgen.GetMediaFileParams{WorkspaceID: workspaceID, ID: before}); errors.Is(err, pgx.ErrNoRows) {
		return nil, appErrors.ErrNotFound
	} else if err != nil {
		return nil, err
	}
	return storage.ListMediaFilesBefore(ctx, storagedbgen.ListMediaFilesBeforeParams{WorkspaceID: workspaceID, BeforeID: before})
}

func DownloadURL(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, actorID, id uuid.UUID) (string, error) {
	if router == nil {
		return "", appErrors.ErrUnavailable
	}
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return "", err
	}
	storage := storagedbgen.New(store.Pool)
	if _, err := storage.GetMediaFile(ctx, storagedbgen.GetMediaFileParams{WorkspaceID: workspaceID, ID: id}); errors.Is(err, pgx.ErrNoRows) {
		return "", appErrors.ErrNotFound
	} else if err != nil {
		return "", err
	}
	reservation, err := storage.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: id})
	if err != nil {
		return "", err
	}
	if reservation.Status != "completed" {
		return "", appErrors.ErrConflict
	}
	client, err := router.For(enums.StorageProvider(reservation.Provider), reservation.Bucket)
	if err != nil {
		return "", err
	}
	return client.SignGet(reservation.ObjectKey, constants.UploadURLDuration, time.Now())
}
