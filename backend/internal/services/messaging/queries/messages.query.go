package queries

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/messagingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/workspaces"
)

func RequireConversation(ctx context.Context, store *repositories.Store, workspaceID, conversationID, actorID uuid.UUID) error {
	if err := workspaces.RequireMembership(ctx, store.Queries, workspaceID, actorID, false); err != nil {
		return err
	}
	_, err := messagingdbgen.New(store.Pool).GetConversationMembership(ctx, messagingdbgen.GetConversationMembershipParams{
		WorkspaceID: workspaceID, ConversationID: conversationID, UserID: actorID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return appErrors.ErrForbidden
	}
	return err
}

func ListMessages(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID) ([]messagingdbgen.WorkspaceMessage, error) {
	return ConversationMessages(ctx, store, workspaceID, workspaceID, actorID, 0)
}

func ConversationMessages(ctx context.Context, store *repositories.Store, workspaceID, conversationID, actorID uuid.UUID, after int64) ([]messagingdbgen.WorkspaceMessage, error) {
	if after < 0 {
		return nil, appErrors.ErrInvalid
	}
	if err := RequireConversation(ctx, store, workspaceID, conversationID, actorID); err != nil {
		return nil, err
	}
	rows, err := messagingdbgen.New(store.Pool).ListConversationMessages(ctx, messagingdbgen.ListConversationMessagesParams{
		WorkspaceID: workspaceID, ConversationID: conversationID, AfterSequence: after,
	})
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Body, err = commands.OpenMessage(store.MessageKey, rows[i].Body, rows[i].Encrypted)
		if err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func ConversationMessage(ctx context.Context, store *repositories.Store, workspaceID, conversationID, actorID, messageID uuid.UUID) (messagingdbgen.WorkspaceMessage, error) {
	var empty messagingdbgen.WorkspaceMessage
	if err := RequireConversation(ctx, store, workspaceID, conversationID, actorID); err != nil {
		return empty, err
	}
	row, err := messagingdbgen.New(store.Pool).GetConversationMessage(ctx, messagingdbgen.GetConversationMessageParams{
		WorkspaceID: workspaceID, ConversationID: conversationID, MessageID: messageID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return empty, appErrors.ErrNotFound
	}
	if err != nil {
		return empty, err
	}
	row.Body, err = commands.OpenMessage(store.MessageKey, row.Body, row.Encrypted)
	return row, err
}
