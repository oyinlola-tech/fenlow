package commands

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/sharingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

type UploadRequestInput struct {
	ExpiresAt time.Time `json:"expiresAt"`
	MaxFiles  int32     `json:"maxFiles"`
	MaxBytes  int64     `json:"maxBytes"`
}

func CreateUploadRequest(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID, input UploadRequestInput) (CreatedShare, error) {
	now := time.Now().UTC()
	if !input.ExpiresAt.After(now) || input.ExpiresAt.After(now.Add(constants.MaxShareDuration)) ||
		input.MaxFiles < 1 || input.MaxFiles > constants.MaxShareFiles || input.MaxBytes < 1 || input.MaxBytes > constants.TrialBytes {
		return CreatedShare{}, appErrors.ErrInvalid
	}
	token, hash, err := lib.NewToken()
	if err != nil {
		return CreatedShare{}, err
	}
	result := CreatedShare{ID: uuid.New(), Token: token, ExpiresAt: input.ExpiresAt}
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.LockForManagement(ctx, q, workspaceID, actorID); err != nil {
			return err
		}
		if err := sharingdbgen.New(tx).CreateUploadRequest(ctx, sharingdbgen.CreateUploadRequestParams{
			ID: result.ID, WorkspaceID: workspaceID, CreatedBy: actorID, TokenHash: hash,
			ExpiresAt: input.ExpiresAt, MaxFiles: input.MaxFiles, MaxBytes: input.MaxBytes,
		}); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "upload_request.created"})
	})
	return result, err
}

func RevokeUploadRequest(ctx context.Context, store *repositories.Store, workspaceID, actorID, id uuid.UUID) error {
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.LockForManagement(ctx, q, workspaceID, actorID); err != nil {
			return err
		}
		count, err := sharingdbgen.New(tx).RevokeUploadRequest(ctx, sharingdbgen.RevokeUploadRequestParams{WorkspaceID: workspaceID, ID: id})
		if err != nil {
			return err
		}
		if count == 0 {
			return appErrors.ErrNotFound
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "upload_request.revoked"})
	})
}
