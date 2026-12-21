package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func SetMessageReply(ctx context.Context, tx pgx.Tx, workspace, conversation, message, reply uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE workspace_messages m SET reply_to = parent.id
		FROM workspace_messages parent
		WHERE m.workspace_id = $1 AND m.conversation_id = $2 AND m.id = $3
		AND parent.workspace_id = $1 AND parent.conversation_id = $2
		AND parent.id = $4 AND parent.id <> m.id AND parent.deleted_at IS NULL`,
		workspace, conversation, message, reply)
	return tag.RowsAffected() == 1, err
}

func MessageReplyMatches(ctx context.Context, tx pgx.Tx, message, reply uuid.UUID) (bool, error) {
	var matches bool
	err := tx.QueryRow(ctx, `SELECT COALESCE(reply_to = $2, false) FROM workspace_messages WHERE id = $1`, message, reply).Scan(&matches)
	return matches, err
}

func MessageHasReply(ctx context.Context, tx pgx.Tx, message uuid.UUID) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `SELECT reply_to IS NOT NULL FROM workspace_messages WHERE id = $1`, message).Scan(&exists)
	return exists, err
}
