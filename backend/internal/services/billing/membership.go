package billing

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/billingdbgen"
	appErrors "fenlow/backend/internal/errors"
)

func CheckMembershipAccess(ctx context.Context, tx pgx.Tx, workspace uuid.UUID, trialEnd time.Time) error {
	account, err := billingdbgen.New(tx).GetBillingAccount(ctx, workspace)
	if errors.Is(err, pgx.ErrNoRows) {
		if !trialEnd.After(time.Now()) {
			return appErrors.ErrLimitReached
		}
		return nil
	}
	if err != nil {
		return err
	}
	if account.Mode == "fixed" && !account.PaidUntil.After(time.Now()) {
		return appErrors.ErrLimitReached
	}
	return nil
}
