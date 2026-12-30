package repositories

import (
	"context"

	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
)

type EncryptedEvent struct {
	ID       uuid.UUID
	Sequence int64
	Epoch    int64
	Kind     string
	Payload  []byte
}

func EncryptedHistory(ctx context.Context, store *Store, conversation, actor, device uuid.UUID, after int64) ([]EncryptedEvent, error) {
	if after < 0 {
		return nil, appErrors.ErrInvalid
	}
	rows, err := store.Pool.Query(ctx, `SELECT e.id,e.sequence,e.epoch,e.kind,e.payload
		FROM messaging_encrypted_events e
		JOIN messaging_event_recipients r ON r.event_id=e.id AND r.device_id=$3
		JOIN messaging_devices d ON d.id=r.device_id AND d.user_id=$2
			AND d.approved_at IS NOT NULL AND d.revoked_at IS NULL
		JOIN conversation_members cm ON cm.conversation_id=e.conversation_id AND cm.user_id=d.user_id
		JOIN conversations c ON c.id=cm.conversation_id
		JOIN workspace_members wm ON wm.workspace_id=c.workspace_id AND wm.user_id=d.user_id
		WHERE e.conversation_id=$1 AND e.sequence>$4 ORDER BY e.sequence LIMIT 100`,
		conversation, actor, device, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []EncryptedEvent
	for rows.Next() {
		var event EncryptedEvent
		if err := rows.Scan(&event.ID, &event.Sequence, &event.Epoch, &event.Kind, &event.Payload); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}
