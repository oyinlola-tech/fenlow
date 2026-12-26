package workers

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/messagingdbgen"
	"fenlow/backend/internal/repositories"
)

func EncryptLegacyMessages(ctx context.Context, store *repositories.Store) {
	for ctx.Err() == nil {
		count := 0
		err := store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
			q := messagingdbgen.New(tx)
			rows, err := q.LockUnencryptedMessages(ctx)
			if err != nil {
				return err
			}
			count = len(rows)
			for _, row := range rows {
				sealed, err := store.ConversationKeys().Seal(row.Body)
				if err != nil {
					return err
				}
				if err := q.EncryptStoredMessage(ctx, messagingdbgen.EncryptStoredMessageParams{
					ID: row.ID, Body: sealed,
				}); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			slog.Error("message encryption migration failed", "error", err)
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
