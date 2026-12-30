package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/validators"
)

func (a *Auth) RequestPasswordReset(ctx context.Context, email string) error {
	email, err := validators.Email(email)
	if err != nil {
		return nil
	}
	return a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		user, err := q.GetUserByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if !user.VerifiedAt.Valid {
			return nil
		}
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", user.ID); err != nil {
			return err
		}
		var recent bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM password_reset_tokens WHERE user_id=$1 AND expires_at > now() + interval '55 minutes')", user.ID).Scan(&recent); err != nil {
			return err
		}
		if recent {
			return nil
		}
		token, hash, err := lib.NewToken()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM password_reset_tokens WHERE user_id=$1", user.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO password_reset_tokens(token_hash,user_id,expires_at) VALUES ($1,$2,now()+interval '1 hour')", hash, user.ID); err != nil {
			return err
		}
		return a.Emails.Enqueue(ctx, tx, jobs.EmailMessage{To: email, Subject: "Reset your Fenlow password",
			Body: fmt.Sprintf("Reset your password: %s/reset-password?token=%s", a.WebURL, token)})
	})
}

func (a *Auth) ResetPassword(ctx context.Context, token, password string) error {
	if token == "" || len(token) > 256 {
		return appErrors.ErrInvalid
	}
	if err := validators.Password(password); err != nil {
		return err
	}
	hash, err := lib.HashPassword(password)
	if err != nil {
		return err
	}
	return a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		var user uuid.UUID
		err := tx.QueryRow(ctx, "DELETE FROM password_reset_tokens WHERE token_hash=$1 AND expires_at>now() RETURNING user_id", lib.TokenHash(token)).Scan(&user)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrInvalid
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE users SET password_hash=$2 WHERE id=$1", user, hash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", user); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "UPDATE staff_sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", user); err != nil {
			return err
		}
		return a.securityNotice(ctx, tx, user, "Fenlow password reset", "Your account password was reset.")
	})
}
