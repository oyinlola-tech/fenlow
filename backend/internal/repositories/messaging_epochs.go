package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
)

func AdvanceMessagingEpoch(ctx context.Context, store *Store, conversation uuid.UUID, expected int64) error {
	if expected < 0 {
		return appErrors.ErrInvalid
	}
	return store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		result, err := tx.Exec(ctx, `UPDATE messaging_encryption_groups
			SET epoch=epoch+1,membership_pending=false,updated_at=now()
			WHERE conversation_id=$1 AND epoch=$2`, conversation, expected)
		if err != nil {
			return err
		}
		if result.RowsAffected() != 1 {
			return appErrors.ErrConflict
		}
		return nil
	})
}
