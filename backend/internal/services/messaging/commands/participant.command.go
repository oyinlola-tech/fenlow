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

func ChangeParticipant(ctx context.Context, store *repositories.Store, workspace, conversation, actor, target uuid.UUID, add bool) error {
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
		member, err := b.GetConversationMembership(ctx, messagingdbgen.GetConversationMembershipParams{
			WorkspaceID: workspace, ConversationID: conversation, UserID: actor,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		current, err := b.GetConversation(ctx, messagingdbgen.GetConversationParams{WorkspaceID: workspace, ID: conversation})
		if err != nil {
			return err
		}
		if current.Kind != "group" || (member.Role != "owner" && (add || actor != target)) {
			return appErrors.ErrForbidden
		}
		if add {
			if err := workspaces.RequireMembership(ctx, q, workspace, target, false); err != nil {
				return err
			}
			return b.AddConversationMember(ctx, messagingdbgen.AddConversationMemberParams{ConversationID: conversation, UserID: target, Role: "member"})
		}
		count, err := b.RemoveConversationMember(ctx, messagingdbgen.RemoveConversationMemberParams{ConversationID: conversation, UserID: target})
		if err != nil {
			return err
		}
		if count == 0 {
			return appErrors.ErrConflict
		}
		return nil
	})
}
