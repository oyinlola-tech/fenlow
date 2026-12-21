package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func UpdateMessageBody(ctx context.Context, tx pgx.Tx, workspace, conversation, sender, message uuid.UUID, body string, deleted bool) (bool, error) {
	statement := `UPDATE workspace_messages SET body = $5, encrypted = true, edited_at = now()
		WHERE workspace_id = $1 AND conversation_id = $2 AND sender_id = $3 AND id = $4 AND deleted_at IS NULL`
	if deleted {
		statement = `UPDATE workspace_messages SET body = $5, encrypted = true, deleted_at = now()
			WHERE workspace_id = $1 AND conversation_id = $2 AND sender_id = $3 AND id = $4 AND deleted_at IS NULL`
	}
	tag, err := tx.Exec(ctx, statement, workspace, conversation, sender, message, body)
	return tag.RowsAffected() == 1, err
}
