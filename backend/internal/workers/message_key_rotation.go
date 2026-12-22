package workers

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
)

func RotateMessageKeys(ctx context.Context, store *repositories.Store) {
	keys := store.ConversationKeys()
	prefix := keys.Prefix()
	if prefix == "" {
		return
	}
	for ctx.Err() == nil {
		count, err := RotateMessageKeysBatch(ctx, store)
		if err != nil {
			slog.Error("message key rotation failed", "error", err)
		}
		if err != nil || count == 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Minute):
			}
		}
	}
}

func RotateMessageKeysBatch(ctx context.Context, store *repositories.Store) (int, error) {
	keys := store.ConversationKeys()
	prefix := keys.Prefix()
	if prefix == "" {
		return 0, nil
	}
	count := 0
	err := store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT id,body FROM workspace_messages
				WHERE encrypted AND left(body,length($1::text)) <> $1
				ORDER BY id LIMIT 100 FOR UPDATE SKIP LOCKED`, prefix)
			if err != nil {
				return err
			}
			type message struct {
				id uuid.UUID
				body string
			}
			var batch []message
			for rows.Next() {
				var m message
				if err := rows.Scan(&m.id, &m.body); err != nil {
					rows.Close()
					return err
				}
				batch = append(batch, m)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			count = len(batch)
			for _, m := range batch {
				plain, err := keys.Open(m.body, true)
				if err != nil {
					return err
				}
				sealed, err := keys.Seal(plain)
				if err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, "UPDATE workspace_messages SET body=$1 WHERE id=$2", sealed, m.id); err != nil {
					return err
				}
			}
			return nil
		})
	return count, err
}
