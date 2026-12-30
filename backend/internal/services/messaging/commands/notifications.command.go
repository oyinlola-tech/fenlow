package commands

import (
	"context"
	"errors"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func ReadNotification(ctx context.Context, store *repositories.Store, workspace, actor, notification uuid.UUID) error {
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if err := workspaces.RequireMembership(ctx, q, workspace, actor, false); err != nil {
			return err
		}
		found, err := repositories.ReadMessageNotification(ctx, tx, workspace, actor, notification)
		if err != nil {
			return err
		}
		if !found {
			return appErrors.ErrNotFound
		}
		return nil
	})
}

func SetConversationMuted(ctx context.Context, store *repositories.Store, workspace, conversation, actor uuid.UUID, muted bool) error {
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspace); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspace, actor, false); err != nil {
			return err
		}
		if _, err := repositoriesConversationMember(ctx, tx, workspace, conversation, actor); err != nil {
			return err
		}
		return repositories.SetConversationMuted(ctx, tx, conversation, actor, muted)
	})
}
