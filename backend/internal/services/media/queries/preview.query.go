package queries

import (
	"context"
	"errors"
	"time"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage/routing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func PreviewURL(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, actorID, mediaID uuid.UUID, kind string) (string, error) {
	if router == nil {
		return "", appErrors.ErrUnavailable
	}
	if kind != constants.MediaThumbnail && kind != constants.MediaVideoPreview {
		return "", appErrors.ErrInvalid
	}
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return "", err
	}
	queries := storagedbgen.New(store.Pool)
	derivative, err := queries.GetMediaDerivative(ctx, storagedbgen.GetMediaDerivativeParams{
		WorkspaceID: workspaceID, MediaFileID: mediaID, Kind: kind,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", appErrors.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	reservation, err := queries.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: mediaID})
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
	return client.SignGet(derivative.ObjectKey, constants.UploadURLDuration, time.Now())
}
