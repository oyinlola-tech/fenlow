package commands

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/sharingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

func RevokeShare(ctx context.Context, store *repositories.Store, workspaceID, actorID, id uuid.UUID) error {
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.LockForManagement(ctx, q, workspaceID, actorID); err != nil {
			return err
		}
		count, err := sharingdbgen.New(tx).RevokeShareLink(ctx, sharingdbgen.RevokeShareLinkParams{WorkspaceID: workspaceID, ID: id})
		if err != nil {
			return err
		}
		if count == 0 {
			return appErrors.ErrNotFound
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "share.revoked"})
	})
}
