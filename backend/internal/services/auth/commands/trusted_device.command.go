package commands

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
)

const TrustedDeviceDuration = 30 * 24 * time.Hour

func (a *Auth) verifyLoginDevice(ctx context.Context, tx pgx.Tx, id uuid.UUID, code, device string) error {
	var passkey, totp bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM customer_passkeys WHERE user_id=$1),
		EXISTS(SELECT 1 FROM customer_totp WHERE user_id=$1 AND confirmed)`, id).Scan(&passkey, &totp); err != nil {
		return err
	}
	if totp {
		if err := a.verifyCustomerMFA(ctx, tx, id, code); err != nil {
			return err
		}
	}
	if passkey {
		var trusted bool
		if device != "" && len(device) <= 256 {
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM trusted_customer_devices WHERE user_id=$1 AND token_hash=$2 AND expires_at>now())", id, lib.TokenHash(device)).Scan(&trusted); err != nil {
				return err
			}
		}
		if !trusted {
			return appErrors.ErrPasskeyRequired
		}
	}
	return nil
}

func issueTrustedDevice(ctx context.Context, tx pgx.Tx, id uuid.UUID) (string, error) {
	token, hash, err := lib.NewToken()
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, "INSERT INTO trusted_customer_devices(token_hash,user_id,expires_at) VALUES ($1,$2,now()+$3 * interval '1 second')", hash, id, int64(TrustedDeviceDuration.Seconds()))
	return token, err
}

func consumeCustomerProof(ctx context.Context, tx pgx.Tx, id uuid.UUID, proof string) error {
	if proof == "" || len(proof) > 256 {
		return appErrors.ErrPasskeyRequired
	}
	tag, err := tx.Exec(ctx, "DELETE FROM customer_security_proofs WHERE token_hash=$1 AND user_id=$2 AND expires_at>now()", lib.TokenHash(proof), id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return appErrors.ErrUnauthenticated
	}
	return nil
}
