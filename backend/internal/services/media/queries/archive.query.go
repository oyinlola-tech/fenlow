package queries

import (
	"context"
	"errors"
	"time"

	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
	"fenlow/backend/internal/storage/routing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ArchiveStatus struct {
	Status string `json:"status"`
	URL    string `json:"url,omitempty"`
}

func GetArchive(ctx context.Context, store *repositories.Store, router *routing.Router, workspaceID, actorID, archiveID uuid.UUID) (ArchiveStatus, error) {
	if router == nil {
		return ArchiveStatus{}, appErrors.ErrUnavailable
	}
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return ArchiveStatus{}, err
	}
	archive, err := storagedbgen.New(store.Pool).GetMediaArchive(ctx, storagedbgen.GetMediaArchiveParams{WorkspaceID: workspaceID, ID: archiveID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ArchiveStatus{}, appErrors.ErrNotFound
	}
	if err != nil {
		return ArchiveStatus{}, err
	}
	if !archive.ExpiresAt.After(time.Now()) || archive.Status == "expired" {
		return ArchiveStatus{Status: "expired"}, nil
	}
	result := ArchiveStatus{Status: archive.Status}
	if archive.Status == "ready" {
		client, err := router.For(enums.StorageProvider(archive.Provider), archive.Bucket)
		if err != nil {
			return ArchiveStatus{}, err
		}
		result.URL, err = client.SignGet(archive.ObjectKey, 15*time.Minute, time.Now())
		if err != nil {
			return ArchiveStatus{}, err
		}
	}
	return result, nil
}
