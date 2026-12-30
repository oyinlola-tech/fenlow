package billing

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/billingdbgen"
	appErrors "fenlow/backend/internal/errors"
)

func PeriodStart(now time.Time) time.Time {
	now = now.UTC()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func Cost(bytes, rate int64) (int64, error) {
	if bytes < 0 || rate < 0 {
		return 0, appErrors.ErrInvalid
	}
	value := new(big.Int).Mul(big.NewInt(bytes), big.NewInt(rate))
	value.Add(value, big.NewInt(999_999_999))
	value.Quo(value, big.NewInt(1_000_000_000))
	if !value.IsInt64() {
		return 0, appErrors.ErrLimitReached
	}
	return value.Int64(), nil
}

func Capacity(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, trialEnd time.Time, used, reserved, requested int64) (int64, error) {
	q := billingdbgen.New(tx)
	account, err := q.GetBillingAccount(ctx, workspaceID)
	if errors.Is(err, pgx.ErrNoRows) {
		if !trialEnd.After(time.Now()) {
			return constants.TrialBytes, appErrors.ErrLimitReached
		}
		return constants.TrialBytes, checkBytes(constants.TrialBytes, used, reserved, requested)
	}
	if err != nil {
		return 0, err
	}
	if account.Mode == "fixed" && !account.PaidUntil.After(time.Now()) {
		return account.MaxBytes, appErrors.ErrLimitReached
	}
	if err := checkBytes(account.MaxBytes, used, reserved, requested); err != nil {
		return account.MaxBytes, err
	}
	if account.Mode == "fixed" {
		return account.MaxBytes, nil
	}
	period, err := q.GetBillingPeriod(ctx, billingdbgen.GetBillingPeriodParams{WorkspaceID: workspaceID, PeriodStart: PeriodStart(time.Now())})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	projected := used + reserved + requested
	if period.PeakBytes > projected {
		projected = period.PeakBytes
	}
	cost, err := Cost(projected, account.RateMinorPerGb)
	if err != nil || cost > account.MonthlyCapMinor {
		return account.MaxBytes, appErrors.ErrLimitReached
	}
	balance, err := q.WalletBalance(ctx, billingdbgen.WalletBalanceParams{WorkspaceID: workspaceID, Currency: account.Currency})
	if err != nil {
		return 0, err
	}
	if cost > period.ChargedMinor && cost-period.ChargedMinor > balance {
		return account.MaxBytes, appErrors.ErrLimitReached
	}
	return account.MaxBytes, nil
}

func checkBytes(limit, used, reserved, requested int64) error {
	if used < 0 || reserved < 0 || requested < 0 || used > limit || reserved > limit-used || requested > limit-used-reserved {
		return appErrors.ErrLimitReached
	}
	return nil
}

func RecordUsage(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, trialEnd time.Time, completedBytes int64) error {
	limit, err := Capacity(ctx, tx, workspaceID, trialEnd, completedBytes, 0, 0)
	if err != nil {
		return err
	}
	if err := recordUsageWarnings(ctx, tx, workspaceID, completedBytes, limit); err != nil {
		return err
	}
	q := billingdbgen.New(tx)
	account, err := q.GetBillingAccount(ctx, workspaceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || account.Mode != "payg" {
		return err
	}
	start := PeriodStart(time.Now())
	if err := q.EnsureBillingPeriod(ctx, billingdbgen.EnsureBillingPeriodParams{WorkspaceID: workspaceID, PeriodStart: start, Currency: account.Currency}); err != nil {
		return err
	}
	period, err := q.GetBillingPeriod(ctx, billingdbgen.GetBillingPeriodParams{WorkspaceID: workspaceID, PeriodStart: start})
	if err != nil || completedBytes <= period.PeakBytes {
		return err
	}
	cost, err := Cost(completedBytes, account.RateMinorPerGb)
	if err != nil {
		return err
	}
	if cost > period.ChargedMinor {
		reference := fmt.Sprintf("usage:%s:%s:%d", workspaceID, start.Format("2006-01"), completedBytes)
		if err := q.AddWalletEntry(ctx, billingdbgen.AddWalletEntryParams{
			WorkspaceID: workspaceID, Currency: account.Currency, DeltaMinor: -(cost - period.ChargedMinor), Reference: reference,
		}); err != nil {
			return err
		}
	}
	return q.UpdateBillingPeriod(ctx, billingdbgen.UpdateBillingPeriodParams{
		WorkspaceID: workspaceID, PeriodStart: start, PeakBytes: completedBytes, ChargedMinor: cost,
	})
}
