package queries

import (
	"context"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/messagingdbgen"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

type ConversationSummary struct {
	ID     uuid.UUID `json:"id"`
	Kind   string    `json:"kind"`
	Name   string    `json:"name"`
	Unread int64     `json:"unread"`
}

func ListConversations(ctx context.Context, store *repositories.Store, workspace, actor uuid.UUID) ([]ConversationSummary, error) {
	if err := workspaces.RequireMembership(ctx, store.Queries, workspace, actor, false); err != nil {
		return nil, err
	}
	b := messagingdbgen.New(store.Pool)
	rows, err := b.ListUserConversations(ctx, messagingdbgen.ListUserConversationsParams{WorkspaceID: workspace, UserID: actor})
	if err != nil {
		return nil, err
	}
	result := make([]ConversationSummary, 0, len(rows))
	for _, row := range rows {
		unread, err := b.CountUnreadMessages(ctx, messagingdbgen.CountUnreadMessagesParams{ConversationID: row.ID, UserID: actor})
		if err != nil {
			return nil, err
		}
		result = append(result, ConversationSummary{ID: row.ID, Kind: row.Kind, Name: row.Name, Unread: unread})
	}
	return result, nil
}
