package commands

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"unicode/utf8"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/messagingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func MutateMessage(ctx context.Context, store *repositories.Store, workspace, conversation, actor, message uuid.UUID, body string, deleted bool) error {
	body = strings.TrimSpace(body)
	if message == uuid.Nil || (!deleted && (!utf8.ValidString(body) || utf8.RuneCountInString(body) < 1 || utf8.RuneCountInString(body) > 4000 || strings.ContainsRune(body, 0))) {
		return appErrors.ErrInvalid
	}
	if deleted {
		body = ""
	}
	sealed, err := lib.Seal(store.MessageKey, []byte(body))
	if err != nil {
		return err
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
		updated, err := repositories.UpdateMessageBody(ctx, tx, workspace, conversation, actor, message, base64.RawStdEncoding.EncodeToString(sealed), deleted)
		if err != nil {
			return err
		}
		if !updated {
			return appErrors.ErrNotFound
		}
		event := "message.edited"
		if deleted {
			event = "message.deleted"
		}
		return b.InsertMessageEvent(ctx, messagingdbgen.InsertMessageEventParams{
			WorkspaceID: workspace, ConversationID: conversation, MessageID: message, EventType: event,
		})
	})
}
