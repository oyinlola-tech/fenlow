package commands

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/messagingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

func CreateConversation(ctx context.Context, store *repositories.Store, workspace, actor uuid.UUID, kind, name string, participants []uuid.UUID) (messagingdbgen.Conversation, error) {
	var result messagingdbgen.Conversation
	name = strings.TrimSpace(name)
	if (kind != "direct" && kind != "group") || len(participants) > 49 || len(participants) == 0 ||
		(kind == "group" && (utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 120)) {
		return result, appErrors.ErrInvalid
	}
	if kind == "direct" {
		name = "Direct conversation"
	}
	seen := map[uuid.UUID]bool{actor: true}
	for _, id := range participants {
		if id == uuid.Nil || seen[id] {
			return result, appErrors.ErrInvalid
		}
		seen[id] = true
	}
	if kind == "direct" && len(participants) != 1 {
		return result, appErrors.ErrInvalid
	}
	err := store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspace); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		for id := range seen {
			if err := workspaces.RequireMembership(ctx, q, workspace, id, false); err != nil {
				return err
			}
		}
		b := messagingdbgen.New(tx)
		var err error
		result, err = b.CreateConversation(ctx, messagingdbgen.CreateConversationParams{WorkspaceID: workspace, Kind: kind, Name: name})
		if err != nil {
			return err
		}
		for id := range seen {
			role := "member"
			if id == actor {
				role = "owner"
			}
			if err := b.AddConversationMember(ctx, messagingdbgen.AddConversationMemberParams{
				ConversationID: result.ID, UserID: id, Role: role,
			}); err != nil {
				return err
			}
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspace, ActorID: actor, Action: "conversation.created"})
	})
	return result, err
}
