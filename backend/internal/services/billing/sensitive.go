package billing

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
)

func RequireSensitiveSession(ctx context.Context, tx pgx.Tx, actor uuid.UUID, token string) error {
	if token == "" {
		return appErrors.ErrUnauthenticated
	}
	var verified bool
	err := tx.QueryRow(ctx, `SELECT COALESCE(sensitive_verified_at >= date_trunc('day',now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC',false)
		FROM sessions WHERE token_hash=$1 AND user_id=$2 AND expires_at>now()`, lib.TokenHash(token), actor).Scan(&verified)
	if err == pgx.ErrNoRows {
		return appErrors.ErrUnauthenticated
	}
	if err != nil {
		return err
	}
	if !verified {
		return appErrors.ErrPasskeyRequired
	}
	return nil
}
