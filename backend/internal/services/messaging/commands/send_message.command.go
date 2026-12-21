package commands

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/messagingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

func SendMessage(ctx context.Context, store *repositories.Store, workspaceID, senderID, clientID uuid.UUID, body string) (messagingdbgen.WorkspaceMessage, error) {
	return SendConversationMessage(ctx, store, workspaceID, workspaceID, senderID, clientID, body)
}

func SendConversationMessage(ctx context.Context, store *repositories.Store, workspaceID, conversationID, senderID, clientID uuid.UUID, body string, replyTo ...uuid.UUID) (messagingdbgen.WorkspaceMessage, error) {
	return SendMessageWithAttachments(ctx, store, workspaceID, conversationID, senderID, clientID, body, replyTo, nil)
}

func SendMessageWithAttachments(ctx context.Context, store *repositories.Store, workspaceID, conversationID, senderID, clientID uuid.UUID, body string, replyTo, files []uuid.UUID) (messagingdbgen.WorkspaceMessage, error) {
	var result messagingdbgen.WorkspaceMessage
	body = strings.TrimSpace(body)
	if len(files) > 10 {
		return result, appErrors.ErrInvalid
	}
	seen := make(map[uuid.UUID]bool, len(files))
	for _, file := range files {
		if file == uuid.Nil || seen[file] {
			return result, appErrors.ErrInvalid
		}
		seen[file] = true
	}
	if clientID == uuid.Nil || !utf8.ValidString(body) || (len(files) == 0 && utf8.RuneCountInString(body) < 1) ||
		utf8.RuneCountInString(body) > 4000 || strings.ContainsRune(body, 0) {
		return result, appErrors.ErrInvalid
	}
	sealed, err := lib.Seal(store.MessageKey, []byte(body))
	if err != nil {
		return result, err
	}
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspaceID, senderID, false); err != nil {
			return err
		}
		b := messagingdbgen.New(tx)
		if _, err := b.GetConversationMembership(ctx, messagingdbgen.GetConversationMembershipParams{
			WorkspaceID: workspaceID, ConversationID: conversationID, UserID: senderID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		existing, err := b.GetWorkspaceMessageByClientID(ctx, messagingdbgen.GetWorkspaceMessageByClientIDParams{
			WorkspaceID: workspaceID, SenderID: senderID, ClientID: clientID,
		})
		if err == nil {
			if existing.ConversationID != conversationID {
				return appErrors.ErrConflict
			}
			matchesFiles, err := repositories.MessageAttachmentsMatch(ctx, tx, existing.ID, files)
			if err != nil {
				return err
			}
			if !matchesFiles {
				return appErrors.ErrConflict
			}
			if len(replyTo) > 0 && replyTo[0] != uuid.Nil {
				matches, err := repositories.MessageReplyMatches(ctx, tx, existing.ID, replyTo[0])
				if err != nil {
					return err
				}
				if !matches {
					return appErrors.ErrConflict
				}
			} else {
				matches, err := repositories.MessageHasReply(ctx, tx, existing.ID)
				if err != nil {
					return err
				}
				if matches {
					return appErrors.ErrConflict
				}
			}
			plain, err := OpenMessage(store.MessageKey, existing.Body, existing.Encrypted)
			if err != nil {
				return err
			}
			if subtle.ConstantTimeCompare([]byte(plain), []byte(body)) != 1 {
				return appErrors.ErrConflict
			}
			result = existing
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		sequence, err := b.AllocateMessageSequence(ctx, messagingdbgen.AllocateMessageSequenceParams{WorkspaceID: workspaceID, ConversationID: conversationID})
		if err != nil {
			return err
		}
		result, err = b.CreateWorkspaceMessage(ctx, messagingdbgen.CreateWorkspaceMessageParams{
			WorkspaceID: workspaceID, SenderID: senderID, ClientID: clientID,
			Body: base64.RawStdEncoding.EncodeToString(sealed), ConversationID: conversationID, Sequence: sequence,
		})
		if err != nil {
			return err
		}
		if len(replyTo) > 0 && replyTo[0] != uuid.Nil {
			ok, err := repositories.SetMessageReply(ctx, tx, workspaceID, conversationID, result.ID, replyTo[0])
			if err != nil {
				return err
			}
			if !ok {
				return appErrors.ErrInvalid
			}
			result, err = b.GetConversationMessage(ctx, messagingdbgen.GetConversationMessageParams{
				WorkspaceID: workspaceID, ConversationID: conversationID, MessageID: result.ID,
			})
			if err != nil {
				return err
			}
		}
		if ok, err := repositories.SetMessageAttachments(ctx, tx, workspaceID, result.ID, files); err != nil {
			return err
		} else if !ok {
			return appErrors.ErrInvalid
		}
		if err := repositories.CreateMessageNotifications(ctx, tx, workspaceID, conversationID, result.ID, senderID); err != nil {
			return err
		}
		return b.InsertMessageEvent(ctx, messagingdbgen.InsertMessageEventParams{
			WorkspaceID: workspaceID, ConversationID: conversationID, MessageID: result.ID, EventType: "message.created",
		})
	})
	if err == nil {
		result.Body = body
	}
	return result, err
}
