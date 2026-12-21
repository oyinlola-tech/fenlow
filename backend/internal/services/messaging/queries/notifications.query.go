package queries

import (
	"context"

	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"

	"github.com/google/uuid"
)

func NotificationInbox(ctx context.Context, store *repositories.Store, workspace, actor uuid.UUID, before *uuid.UUID) ([]dtos.MessageNotification, error) {
	if err := workspaces.RequireMembership(ctx, store.Queries, workspace, actor, false); err != nil {
		return nil, err
	}
	return repositories.ListMessageNotifications(ctx, store, workspace, actor, 50, before)
}

func ConversationMuted(ctx context.Context, store *repositories.Store, workspace, conversation, actor uuid.UUID) (bool, error) {
	if err := RequireConversation(ctx, store, workspace, conversation, actor); err != nil {
		return false, err
	}
	return repositories.ConversationMuted(ctx, store, conversation, actor)
}
