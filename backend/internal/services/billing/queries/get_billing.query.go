package queries

import (
	"context"
	"errors"
	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/billing"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"time"
)

type Overview struct {
	Enabled bool `json:"enabled"`
	Currency string `json:"currency"`
	Mode string `json:"mode"`
	MaxBytes int64 `json:"maxBytes"`
	BalanceMinor int64 `json:"balanceMinor"`
	MonthlyCapMinor int64 `json:"monthlyCapMinor"`
	RateMinorPerGB int64 `json:"rateMinorPerGb"`
	FixedBytes int64 `json:"fixedBytes"`
	FixedPriceMinor int64 `json:"fixedPriceMinor"`
	PaidUntil *time.Time `json:"paidUntil"`
 TrialUntil *time.Time `json:"trialUntil"`
	Invoices []Invoice `json:"invoices"`
}

type Invoice struct {
	PeriodStart time.Time `json:"periodStart"`
	AmountMinor int64 `json:"amountMinor"`
	Currency string `json:"currency"`
}

func GetBilling(ctx context.Context, service *billing.Service, workspaceID, actorID uuid.UUID) (Overview, error) {
	result := Overview{Invoices: []Invoice{}}
	err := service.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && member.Role != "owner") { return appErrors.Forbidden }
		if err != nil { return err }
		s := service.Settings
		result.Enabled, result.Currency = service.Provider != nil, s.Currency
		result.FixedBytes, result.FixedPriceMinor = s.FixedBytes, s.FixedPriceMinor
		result.MaxBytes, result.RateMinorPerGB, result.MonthlyCapMinor = s.PaygMaxBytes, s.RateMinorPerGB, s.MonthlyCapMinor
		b := billingdbgen.New(tx)
		account, err := b.GetBillingAccount(ctx, workspaceID)
		if err == nil {
			result.Mode, result.Currency, result.MaxBytes = account.Mode, account.Currency, account.MaxBytes
			result.RateMinorPerGB, result.MonthlyCapMinor = account.RateMinorPerGb, account.MonthlyCapMinor
			if account.Mode == "fixed" { result.PaidUntil = &account.PaidUntil }
			result.BalanceMinor, err = b.WalletBalance(ctx, billingdbgen.WalletBalanceParams{WorkspaceID: workspaceID, Currency: account.Currency})
		}
		if errors.Is(err, pgx.ErrNoRows) {
			workspace, err := q.LockWorkspace(ctx, workspaceID)
			if err != nil { return err }
			result.Mode = "none"
			if workspace.TrialEndsAt.After(time.Now()) {
				result.Mode = "trial"
				result.TrialUntil = &workspace.TrialEndsAt
			}
		} else if err != nil { return err }
		rows, err := b.ListBillingInvoices(ctx, workspaceID)
		if err != nil { return err }
		for _, row := range rows {
			result.Invoices = append(result.Invoices, Invoice{PeriodStart: row.PeriodStart, AmountMinor: row.AmountMinor, Currency: row.Currency})
		}
		return nil
	})
	return result, err
}
