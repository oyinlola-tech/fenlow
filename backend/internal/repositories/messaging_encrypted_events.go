package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
)

type EncryptedEventInput struct {
	Conversation uuid.UUID
	Actor        uuid.UUID
	Device       uuid.UUID
	ClientID     uuid.UUID
	Epoch        int64
	Kind         string
	Payload      []byte
	Recipients   []uuid.UUID
}

func AppendEncryptedEvent(ctx context.Context, store *Store, input EncryptedEventInput) (uuid.UUID, error) {
	if len(input.Recipients) == 0 || len(input.Recipients) > 1000 || input.Epoch < 0 || input.ClientID == uuid.Nil || len(input.Payload) == 0 || len(input.Payload) > 1<<20 ||
		(input.Kind != "application" && input.Kind != "proposal" && input.Kind != "commit" && input.Kind != "welcome") {
		return uuid.Nil, appErrors.ErrInvalid
	}
	recipients := make(map[uuid.UUID]bool, len(input.Recipients))
	for _, recipient := range input.Recipients {
		if recipient == uuid.Nil || recipients[recipient] {
			return uuid.Nil, appErrors.ErrInvalid
		}
		recipients[recipient] = true
	}
	var id uuid.UUID
	err := store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		var authorized uuid.UUID
		err := tx.QueryRow(ctx, `SELECT d.id FROM messaging_devices d
			JOIN conversation_members cm ON cm.user_id=d.user_id AND cm.conversation_id=$1
			JOIN conversations c ON c.id=cm.conversation_id
			JOIN workspace_members wm ON wm.workspace_id=c.workspace_id AND wm.user_id=d.user_id
			WHERE d.id=$2 AND d.user_id=$3 AND d.approved_at IS NOT NULL AND d.revoked_at IS NULL
			FOR SHARE OF d,cm,wm`, input.Conversation, input.Device, input.Actor).Scan(&authorized)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		var locked uuid.UUID
		err = tx.QueryRow(ctx, `SELECT conversation_id FROM messaging_encryption_groups
			WHERE conversation_id=$1 FOR UPDATE`, input.Conversation).Scan(&locked)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrConflict
		}
		if err != nil {
			return err
		}
		existing, found, err := existingEncryptedEvent(ctx, tx, input, recipients)
		if err != nil {
			return err
		}
		if found {
			id = existing
			return nil
		}
		var sequence int64
		err = tx.QueryRow(ctx, `UPDATE messaging_encryption_groups SET next_sequence=next_sequence+1,updated_at=now(),
			epoch=epoch+CASE WHEN $3='commit' THEN 1 ELSE 0 END,
			membership_pending=CASE WHEN $3='commit' THEN false ELSE membership_pending END
			WHERE conversation_id=$1 AND epoch=$2 AND (NOT membership_pending OR $3='commit')
			RETURNING next_sequence-1`, input.Conversation, input.Epoch, input.Kind).Scan(&sequence)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrConflict
		}
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO messaging_encrypted_events
			(conversation_id,device_id,client_id,epoch,sequence,kind,payload)
			VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`, input.Conversation, input.Device,
			input.ClientID, input.Epoch, sequence, input.Kind, input.Payload).Scan(&id)
		if err != nil {
			return err
		}
		for _, recipient := range input.Recipients {
			result, err := tx.Exec(ctx, `INSERT INTO messaging_event_recipients(event_id,device_id)
				SELECT $1,d.id FROM messaging_devices d
				JOIN conversation_members cm ON cm.user_id=d.user_id AND cm.conversation_id=$2
				JOIN conversations c ON c.id=cm.conversation_id
				JOIN workspace_members wm ON wm.workspace_id=c.workspace_id AND wm.user_id=d.user_id
				WHERE d.id=$3 AND d.approved_at IS NOT NULL AND d.revoked_at IS NULL
				FOR SHARE OF d,cm,wm`, id, input.Conversation, recipient)
			if err != nil {
				return err
			}
			if result.RowsAffected() != 1 {
				return appErrors.ErrForbidden
			}
		}
		return nil
	})
	return id, err
}
