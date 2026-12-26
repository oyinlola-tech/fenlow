package queries

import (
	"context"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/sharingdbgen"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

type ShareSummary struct {
	ID        uuid.UUID `json:"id"`
	ExpiresAt time.Time `json:"expiresAt"`
	CreatedAt time.Time `json:"createdAt"`
}

func ListShares(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID) ([]ShareSummary, error) {
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, true); err != nil {
		return nil, err
	}
	rows, err := sharingdbgen.New(store.Pool).ListShareLinks(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	result := make([]ShareSummary, 0, len(rows))
	for _, row := range rows {
		result = append(result, ShareSummary{ID: row.ID, ExpiresAt: row.ExpiresAt, CreatedAt: row.CreatedAt})
	}
	return result, nil
}

type UploadRequestSummary struct {
	ID        uuid.UUID `json:"id"`
	ExpiresAt time.Time `json:"expiresAt"`
	MaxFiles  int32     `json:"maxFiles"`
	MaxBytes  int64     `json:"maxBytes"`
}

func ListUploadRequests(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID) ([]UploadRequestSummary, error) {
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, true); err != nil {
		return nil, err
	}
	rows, err := sharingdbgen.New(store.Pool).ListUploadRequests(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	result := make([]UploadRequestSummary, 0, len(rows))
	for _, row := range rows {
		result = append(result, UploadRequestSummary{ID: row.ID, ExpiresAt: row.ExpiresAt, MaxFiles: row.MaxFiles, MaxBytes: row.MaxBytes})
	}
	return result, nil
}
