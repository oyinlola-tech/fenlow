package repositories

import (
	"context"

	"fenlow/backend/internal/dtos"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func CreateMessageNotifications(ctx context.Context, tx pgx.Tx, workspace, conversation, message, sender uuid.UUID) error {
	_, err := tx.Exec(ctx, `INSERT INTO message_notifications(workspace_id, conversation_id, message_id, user_id)
		SELECT $1, $2, $3, cm.user_id FROM conversation_members cm
		JOIN workspace_members wm ON wm.user_id = cm.user_id AND wm.workspace_id = $1
		LEFT JOIN conversation_notification_preferences p ON p.conversation_id = cm.conversation_id AND p.user_id = cm.user_id
		WHERE cm.conversation_id = $2 AND cm.user_id <> $4 AND COALESCE(p.muted, false) = false
		ON CONFLICT (message_id, user_id) DO NOTHING`, workspace, conversation, message, sender)
	return err
}

func ListMessageNotifications(ctx context.Context, store *Store, workspace, actor uuid.UUID, limit int, before *uuid.UUID) ([]dtos.MessageNotification, error) {
	rows, err := store.Pool.Query(ctx, `SELECT n.id, n.conversation_id, c.name, n.message_id, n.created_at, n.read_at IS NOT NULL
		FROM message_notifications n JOIN conversations c ON c.id = n.conversation_id
		JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id = n.user_id
		JOIN workspace_members wm ON wm.workspace_id = n.workspace_id AND wm.user_id = n.user_id
		WHERE n.workspace_id = $1 AND n.user_id = $2
		AND ($4::uuid IS NULL OR (n.created_at, n.id) < (SELECT created_at, id FROM message_notifications WHERE id = $4 AND user_id = $2 AND workspace_id = $1))
		ORDER BY n.created_at DESC, n.id DESC LIMIT $3`, workspace, actor, limit, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]dtos.MessageNotification, 0)
	for rows.Next() {
		var item dtos.MessageNotification
		if err := rows.Scan(&item.ID, &item.ConversationID, &item.ConversationName, &item.MessageID, &item.CreatedAt, &item.Read); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func ReadMessageNotification(ctx context.Context, tx pgx.Tx, workspace, actor, notification uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE message_notifications n SET read_at = COALESCE(read_at, now())
		WHERE n.id = $3 AND n.workspace_id = $1 AND n.user_id = $2
		AND EXISTS (SELECT 1 FROM conversation_members cm JOIN workspace_members wm ON wm.user_id = cm.user_id
		WHERE cm.conversation_id = n.conversation_id AND cm.user_id = $2 AND wm.workspace_id = $1)`, workspace, actor, notification)
	return tag.RowsAffected() == 1, err
}

func SetConversationMuted(ctx context.Context, tx pgx.Tx, conversation, actor uuid.UUID, muted bool) error {
	_, err := tx.Exec(ctx, `INSERT INTO conversation_notification_preferences(conversation_id, user_id, muted)
		VALUES ($1, $2, $3) ON CONFLICT (conversation_id, user_id) DO UPDATE SET muted = EXCLUDED.muted`,
		conversation, actor, muted)
	return err
}

func ConversationMuted(ctx context.Context, store *Store, conversation, actor uuid.UUID) (bool, error) {
	var muted bool
	err := store.Pool.QueryRow(ctx, `SELECT COALESCE((SELECT muted FROM conversation_notification_preferences
		WHERE conversation_id = $1 AND user_id = $2), false)`, conversation, actor).Scan(&muted)
	return muted, err
}

func MessageNotificationRecipients(ctx context.Context, tx pgx.Tx, message uuid.UUID) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT user_id FROM message_notifications WHERE message_id = $1`, message)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var recipients []uuid.UUID
	for rows.Next() {
		var user uuid.UUID
		if err := rows.Scan(&user); err != nil {
			return nil, err
		}
		recipients = append(recipients, user)
	}
	return recipients, rows.Err()
}
