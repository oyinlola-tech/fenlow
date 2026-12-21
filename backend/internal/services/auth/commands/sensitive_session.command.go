package commands

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
)

func markSensitiveSession(ctx context.Context, tx pgx.Tx, id uuid.UUID, token string) error {
	if token == "" {
		return appErrors.ErrUnauthenticated
	}
	tag, err := tx.Exec(ctx, "UPDATE sessions SET sensitive_verified_at=now() WHERE token_hash=$1 AND user_id=$2 AND expires_at>now()", lib.TokenHash(token), id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return appErrors.ErrUnauthenticated
	}
	return nil
}

func (a *Auth) VerifySensitiveSession(ctx context.Context, id uuid.UUID, token, password, code string) error {
	return a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := a.lockCustomer(ctx, q, tx, id, password); err != nil {
			return err
		}
		var passkey bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_passkeys WHERE user_id=$1)", id).Scan(&passkey); err != nil {
			return err
		}
		if passkey {
			return appErrors.ErrPasskeyRequired
		}
		if err := a.verifyCustomerMFA(ctx, tx, id, code); err != nil {
			return err
		}
		return markSensitiveSession(ctx, tx, id, token)
	})
}
