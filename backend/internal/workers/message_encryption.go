package workers

import (
	"context"
	"encoding/base64"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/messagingdbgen"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
)

func EncryptLegacyMessages(ctx context.Context, store *repositories.Store, key []byte) {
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
				sealed, err := lib.Seal(key, []byte(row.Body))
				if err != nil {
					return err
				}
				if err := q.EncryptStoredMessage(ctx, messagingdbgen.EncryptStoredMessageParams{
					ID: row.ID, Body: base64.RawStdEncoding.EncodeToString(sealed),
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
