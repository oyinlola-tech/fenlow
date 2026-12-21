package commands

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/jobs"
)

func (a *Auth) securityNotice(ctx context.Context, tx pgx.Tx, id uuid.UUID, subject, detail string) error {
	if _, err := tx.Exec(ctx, "DELETE FROM trusted_customer_devices WHERE user_id=$1", id); err != nil {
		return err
	}
	user, err := dbgen.New(tx).GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	return a.Emails.Enqueue(ctx, tx, jobs.EmailMessage{
		To: user.Email, Subject: subject,
		Body: detail + "\nIf you did not make this change, reset your password and contact Fenlow support.",
	})
}
