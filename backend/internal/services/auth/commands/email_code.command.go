package commands

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/validators"
)

const emailCodeAttempts = 5

func (a *Auth) emailCodeHash(id uuid.UUID, code string) []byte {
	mac := hmac.New(sha256.New, lib.CustomerAuthenticatorKey(a.Store.MessageKey))
	_, _ = mac.Write([]byte("email-verification:" + id.String() + ":" + code))
	return mac.Sum(nil)
}

func (a *Auth) addEmailCode(ctx context.Context, tx pgx.Tx, user uuid.UUID, tokenHash []byte) (string, error) {
	if len(a.Store.MessageKey) != 32 {
		return "", appErrors.ErrUnavailable
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", number.Int64())
	_, err = tx.Exec(ctx, "UPDATE verification_tokens SET code_hash=$2 WHERE token_hash=$1", tokenHash, a.emailCodeHash(user, code))
	return code, err
}

func (a *Auth) VerifyEmailCode(ctx context.Context, email, code string) error {
	email, err := validators.Email(email)
	if err != nil || len(code) != 6 || len(a.Store.MessageKey) != 32 {
		return appErrors.ErrInvalid
	}
	for _, digit := range code {
		if digit < '0' || digit > '9' {
			return appErrors.ErrInvalid
		}
	}
	valid := false
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		user, err := q.GetUserByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", user.ID); err != nil {
			return err
		}
		var tokenHash, expected []byte
		var attempts int
		err = tx.QueryRow(ctx, `SELECT token_hash,code_hash,code_attempts FROM verification_tokens
			WHERE user_id=$1 AND expires_at>$2 AND code_hash IS NOT NULL ORDER BY expires_at DESC LIMIT 1 FOR UPDATE`, user.ID, time.Now()).Scan(&tokenHash, &expected, &attempts)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if attempts >= emailCodeAttempts {
			return nil
		}
		if !hmac.Equal(expected, a.emailCodeHash(user.ID, code)) {
			_, err = tx.Exec(ctx, "UPDATE verification_tokens SET code_attempts=code_attempts+1 WHERE token_hash=$1", tokenHash)
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM verification_tokens WHERE user_id=$1", user.ID); err != nil {
			return err
		}
		if err := q.VerifyUser(ctx, user.ID); err != nil {
			return err
		}
		valid = true
		return nil
	})
	if err != nil {
		return err
	}
	if !valid {
		return appErrors.ErrInvalid
	}
	return nil
}
