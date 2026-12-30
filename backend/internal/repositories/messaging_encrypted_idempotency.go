package repositories

import (
	"bytes"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	appErrors "fenlow/backend/internal/errors"
)

func existingEncryptedEvent(ctx context.Context, tx pgx.Tx, input EncryptedEventInput, recipients map[uuid.UUID]bool) (uuid.UUID, bool, error) {
	var id uuid.UUID
	var epoch int64
	var kind string
	var payload []byte
	err := tx.QueryRow(ctx, `SELECT id,epoch,kind,payload FROM messaging_encrypted_events
		WHERE conversation_id=$1 AND device_id=$2 AND client_id=$3`,
		input.Conversation, input.Device, input.ClientID).Scan(&id, &epoch, &kind, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	if epoch != input.Epoch || kind != input.Kind || !bytes.Equal(payload, input.Payload) {
		return uuid.Nil, false, appErrors.ErrConflict
	}
	rows, err := tx.Query(ctx, "SELECT device_id FROM messaging_event_recipients WHERE event_id=$1", id)
	if err != nil {
		return uuid.Nil, false, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var recipient uuid.UUID
		if err := rows.Scan(&recipient); err != nil {
			return uuid.Nil, false, err
		}
		if !recipients[recipient] {
			return uuid.Nil, false, appErrors.ErrConflict
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return uuid.Nil, false, err
	}
	if count != len(recipients) {
		return uuid.Nil, false, appErrors.ErrConflict
	}
	return id, true, nil
}
