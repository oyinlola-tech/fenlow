package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	appErrors "fenlow/backend/internal/errors"
)

func ClaimMessagingKeyPackage(ctx context.Context, store *Store, user uuid.UUID) ([]byte, error) {
	var payload []byte
	err := store.Pool.QueryRow(ctx, `WITH available AS (
		SELECT p.id FROM messaging_key_packages p
		JOIN messaging_devices d ON d.id=p.device_id
		WHERE d.user_id=$1 AND d.approved_at IS NOT NULL AND d.revoked_at IS NULL
		AND p.consumed_at IS NULL AND p.expires_at>now()
		ORDER BY p.created_at,p.id LIMIT 1 FOR UPDATE OF p SKIP LOCKED FOR SHARE OF d
	) UPDATE messaging_key_packages p SET consumed_at=now()
	FROM available WHERE p.id=available.id RETURNING p.package`, user).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, appErrors.ErrNotFound
	}
	return payload, err
}
