package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/messagingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

func UpdateCursor(ctx context.Context, store *repositories.Store, workspaceID, conversationID, actorID uuid.UUID, delivered, read int64) error {
	if delivered < 0 || read < 0 || read > delivered {
		return appErrors.ErrInvalid
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspaceID, actorID, false); err != nil {
			return err
		}
		b := messagingdbgen.New(tx)
		if _, err := b.GetConversationMembership(ctx, messagingdbgen.GetConversationMembershipParams{
			WorkspaceID: workspaceID, ConversationID: conversationID, UserID: actorID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		count, err := b.UpdateConversationCursor(ctx, messagingdbgen.UpdateConversationCursorParams{
			ConversationID: conversationID, UserID: actorID, DeliveredSequence: delivered, ReadSequence: read, WorkspaceID: workspaceID,
		})
		if err != nil {
			return err
		}
		if count == 0 {
			return appErrors.ErrInvalid
		}
		return nil
	})
}
