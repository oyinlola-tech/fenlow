package commands

import (
	"context"
	"errors"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/messagingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func SetMessageReaction(ctx context.Context, store *repositories.Store, workspace, conversation, actor, message uuid.UUID, reaction string, add bool) error {
	if message == uuid.Nil || !constants.ValidMessageReaction(reaction) {
		return appErrors.ErrInvalid
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspace); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspace, actor, false); err != nil {
			return err
		}
		b := messagingdbgen.New(tx)
		if _, err := b.GetConversationMembership(ctx, messagingdbgen.GetConversationMembershipParams{
			WorkspaceID: workspace, ConversationID: conversation, UserID: actor,
		}); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		if _, err := b.GetConversationMessage(ctx, messagingdbgen.GetConversationMessageParams{
			WorkspaceID: workspace, ConversationID: conversation, MessageID: message,
		}); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		} else if err != nil {
			return err
		}
		var active bool
		if err := tx.QueryRow(ctx, `SELECT deleted_at IS NULL FROM workspace_messages WHERE id = $1`, message).Scan(&active); err != nil {
			return err
		}
		if !active {
			return appErrors.ErrNotFound
		}
		changed, err := repositories.SetMessageReaction(ctx, tx, message, actor, reaction, add)
		if err != nil || !changed {
			return err
		}
		return b.InsertMessageEvent(ctx, messagingdbgen.InsertMessageEventParams{
			WorkspaceID: workspace, ConversationID: conversation, MessageID: message, EventType: "message.reactions",
		})
	})
}
