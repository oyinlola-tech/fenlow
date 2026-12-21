package repositories

import (
	"context"

	"fenlow/backend/internal/dtos"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func SetMessageReaction(ctx context.Context, tx pgx.Tx, message, actor uuid.UUID, reaction string, add bool) (bool, error) {
	statement := `DELETE FROM message_reactions WHERE message_id = $1 AND user_id = $2 AND reaction = $3`
	if add {
		statement = `INSERT INTO message_reactions(message_id, user_id, reaction) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`
	}
	tag, err := tx.Exec(ctx, statement, message, actor, reaction)
	return tag.RowsAffected() > 0, err
}

func MessageReactions(ctx context.Context, store *Store, workspace, conversation uuid.UUID, messages []uuid.UUID) (map[uuid.UUID][]dtos.Reaction, error) {
	result := make(map[uuid.UUID][]dtos.Reaction)
	if len(messages) == 0 {
		return result, nil
	}
	rows, err := store.Pool.Query(ctx, `SELECT r.message_id, r.user_id, r.reaction
		FROM message_reactions r JOIN workspace_messages m ON m.id = r.message_id
		WHERE m.workspace_id = $1 AND m.conversation_id = $2 AND m.id = ANY($3) AND m.deleted_at IS NULL
		ORDER BY r.created_at, r.user_id, r.reaction`, workspace, conversation, messages)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var reaction dtos.Reaction
		if err := rows.Scan(&id, &reaction.UserID, &reaction.Kind); err != nil {
			return nil, err
		}
		result[id] = append(result[id], reaction)
	}
	return result, rows.Err()
}
