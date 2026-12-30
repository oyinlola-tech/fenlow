package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/validators"
)

func (a *Auth) ResendVerification(ctx context.Context, email string) error {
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
		if user.VerifiedAt.Valid {
			return nil
		}
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", user.ID); err != nil {
			return err
		}
		var recent bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM verification_tokens WHERE user_id=$1
			AND expires_at > now() + $2 * interval '1 second')`, user.ID, int64(constants.VerificationDuration.Seconds())-60).Scan(&recent); err != nil {
			return err
		}
		if recent {
			return nil
		}
		token, hash, err := lib.NewToken()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM verification_tokens WHERE user_id=$1", user.ID); err != nil {
			return err
		}
		if err := q.CreateVerificationToken(ctx, dbgen.CreateVerificationTokenParams{TokenHash: hash, UserID: user.ID, ExpiresAt: time.Now().Add(constants.VerificationDuration)}); err != nil {
			return err
		}
		code, err := a.addEmailCode(ctx, tx, user.ID, hash)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO signup_security_events(outcome,user_id,correlation_id) VALUES ('verification_email_queued',$1,$2)", user.ID, chimiddleware.GetReqID(ctx)); err != nil {
			return err
		}
		return a.Emails.Enqueue(ctx, tx, jobs.EmailMessage{To: email, VerificationUserID: user.ID.String(), CorrelationID: chimiddleware.GetReqID(ctx), Subject: "Verify your Fenlow email",
			Body: fmt.Sprintf("Verification code: %s\nVerify your email: %s/verify-email?token=%s", code, a.WebURL, token)})
	})
}
