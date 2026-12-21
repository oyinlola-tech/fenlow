package billing

import (
	"context"
	"errors"
	"fenlow/backend/internal/databases/billingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"time"
)

func CheckMembershipAccess(ctx context.Context, tx pgx.Tx, workspace uuid.UUID, trialEnd time.Time) error {
	account, err := billingdbgen.New(tx).GetBillingAccount(ctx, workspace)
	if errors.Is(err, pgx.ErrNoRows) {
		if !trialEnd.After(time.Now()) { return appErrors.LimitReached }
		return nil
	}
	if err != nil { return err }
	if account.Mode == "fixed" && !account.PaidUntil.After(time.Now()) { return appErrors.LimitReached }
	return nil
}
