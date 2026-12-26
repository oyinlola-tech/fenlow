package queries

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/sharingdbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/storage/routing"
)

func activeShare(ctx context.Context, store *repositories.Store, token, password string) (sharingdbgen.ShareLink, error) {
	var empty sharingdbgen.ShareLink
	if len(token) != 43 || len(password) > 128 {
		return empty, appErrors.ErrNotFound
	}
	share, err := sharingdbgen.New(store.Pool).GetActiveShare(ctx, lib.TokenHash(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return empty, appErrors.ErrNotFound
	}
	if err != nil {
		return empty, err
	}
	if share.PasswordHash != "" && !lib.CheckPassword(password, share.PasswordHash) {
		return empty, appErrors.ErrUnauthenticated
	}
	return share, nil
}

func SharedFiles(ctx context.Context, store *repositories.Store, token, password string) ([]storagedbgen.MediaFile, error) {
	share, err := activeShare(ctx, store, token, password)
	if err != nil {
		return nil, err
	}
	ids, err := sharingdbgen.New(store.Pool).ListShareFileIDs(ctx, share.ID)
	if err != nil {
		return nil, err
	}
	files := make([]storagedbgen.MediaFile, 0, len(ids))
	for _, id := range ids {
		file, err := storagedbgen.New(store.Pool).GetMediaFile(ctx, storagedbgen.GetMediaFileParams{WorkspaceID: share.WorkspaceID, ID: id})
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

func SharedDownload(ctx context.Context, store *repositories.Store, router *routing.Router, token, password string, id uuid.UUID) (string, error) {
	if router == nil {
		return "", appErrors.ErrUnavailable
	}
	share, err := activeShare(ctx, store, token, password)
	if err != nil {
		return "", err
	}
	ids, err := sharingdbgen.New(store.Pool).ListShareFileIDs(ctx, share.ID)
	if err != nil {
		return "", err
	}
	found := false
	for _, fileID := range ids {
		if fileID == id {
			found = true
			break
		}
	}
	if !found {
		return "", appErrors.ErrNotFound
	}
	reservation, err := storagedbgen.New(store.Pool).GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: share.WorkspaceID, ID: id})
	if err != nil {
		return "", err
	}
	if reservation.Status != "completed" {
		return "", appErrors.ErrNotFound
	}
	client, err := router.For(enums.StorageProvider(reservation.Provider), reservation.Bucket)
	if err != nil {
		return "", err
	}
	duration := time.Until(share.ExpiresAt)
	if duration > constants.UploadURLDuration {
		duration = constants.UploadURLDuration
	}
	if duration < time.Second {
		return "", appErrors.ErrNotFound
	}
	return client.SignGet(reservation.ObjectKey, duration, time.Now())
}
