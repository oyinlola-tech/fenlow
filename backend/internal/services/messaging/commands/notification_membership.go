package commands

import (
	"context"
	"errors"

	"fenlow/backend/internal/databases/messagingdbgen"
	appErrors "fenlow/backend/internal/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func repositoriesConversationMember(ctx context.Context, tx pgx.Tx, workspace, conversation, actor uuid.UUID) (bool, error) {
	_, err := messagingdbgen.New(tx).GetConversationMembership(ctx, messagingdbgen.GetConversationMembershipParams{
		WorkspaceID: workspace, ConversationID: conversation, UserID: actor,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, appErrors.ErrForbidden
	}
	return err == nil, err
}
