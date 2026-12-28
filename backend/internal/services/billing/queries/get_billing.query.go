package queries

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/billing"
)

type Overview struct {
	SubscriptionAvailable bool                   `json:"subscriptionAvailable"`
	SubscriptionStatus    string                 `json:"subscriptionStatus"`
	Enabled               bool                   `json:"enabled"`
	Currency              string                 `json:"currency"`
	BillingCountry        string                 `json:"billingCountry"`
	Mode                  string                 `json:"mode"`
	MaxBytes              int64                  `json:"maxBytes"`
	BalanceMinor          int64                  `json:"balanceMinor"`
	MonthlyCapMinor       int64                  `json:"monthlyCapMinor"`
	RateMinorPerGB        int64                  `json:"rateMinorPerGb"`
	FixedBytes            int64                  `json:"fixedBytes"`
	FixedPriceMinor       int64                  `json:"fixedPriceMinor"`
	PaidUntil             *time.Time             `json:"paidUntil"`
	TrialUntil            *time.Time             `json:"trialUntil"`
	UsageWarnings         []billing.UsageWarning `json:"usageWarnings"`
	Invoices              []Invoice              `json:"invoices"`
}

type Invoice struct {
	PeriodStart time.Time `json:"periodStart"`
	AmountMinor int64     `json:"amountMinor"`
	Currency    string    `json:"currency"`
}

func GetBilling(ctx context.Context, service *billing.Service, workspaceID, actorID uuid.UUID, country string) (Overview, error) {
	result := Overview{Invoices: []Invoice{}}
	err := service.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && member.Role != "owner") {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		s := service.Settings
		currency := "USD"
		var savedCountry, savedCurrency string
		countryErr := tx.QueryRow(ctx, "SELECT country,currency FROM workspace_billing_countries WHERE workspace_id=$1", workspaceID).Scan(&savedCountry, &savedCurrency)
		if countryErr != nil && !errors.Is(countryErr, pgx.ErrNoRows) {
			return countryErr
		}
		if countryErr == nil {
			result.BillingCountry, currency = savedCountry, savedCurrency
		}
		if country != "" {
			selected, err := billing.CurrencyForCountry(country)
			if err != nil {
				return err
			}
			if countryErr == nil && selected != savedCurrency {
				return appErrors.ErrConflict
			}
			currency = selected
		}
		b := billingdbgen.New(tx)
		account, accountErr := b.GetBillingAccount(ctx, workspaceID)
		if accountErr != nil && !errors.Is(accountErr, pgx.ErrNoRows) {
			return accountErr
		}
		if accountErr == nil {
			if country != "" && currency != account.Currency {
				return appErrors.ErrConflict
			}
			currency = account.Currency
		}
		priced, priceErr := billing.Price(ctx, tx, s, currency)
		if priceErr != nil && !errors.Is(priceErr, appErrors.ErrUnavailable) {
			return priceErr
		}
		result.Enabled = service.Provider != nil && priceErr == nil
		result.SubscriptionAvailable = result.Enabled && currency == "USD" && service.SubscriptionProductUSD != "" && (accountErr != nil || (account.Mode == "fixed" && !account.PaidUntil.After(time.Now())))
		err = tx.QueryRow(ctx, `SELECT status FROM fixed_subscriptions WHERE workspace_id=$1
			ORDER BY created_at DESC LIMIT 1`, workspaceID).Scan(&result.SubscriptionStatus)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		result.Currency = currency
		result.FixedBytes, result.MaxBytes = s.FixedBytes, s.PaygMaxBytes
		if priceErr == nil {
			result.FixedPriceMinor, result.RateMinorPerGB, result.MonthlyCapMinor = priced.FixedPriceMinor, priced.RateMinorPerGB, priced.MonthlyCapMinor
		}
		if accountErr == nil {
			result.Mode, result.MaxBytes = account.Mode, account.MaxBytes
			result.RateMinorPerGB, result.MonthlyCapMinor = account.RateMinorPerGb, account.MonthlyCapMinor
			if account.Mode == "fixed" {
				result.PaidUntil = &account.PaidUntil
			}
			result.BalanceMinor, err = b.WalletBalance(ctx, billingdbgen.WalletBalanceParams{WorkspaceID: workspaceID, Currency: currency})
			if err != nil {
				return err
			}
		} else {
			workspace, err := q.LockWorkspace(ctx, workspaceID)
			if err != nil {
				return err
			}
			result.Mode = "none"
			if workspace.TrialEndsAt.After(time.Now()) {
				result.Mode = "trial"
				result.TrialUntil = &workspace.TrialEndsAt
			}
		}
		result.UsageWarnings, err = billing.ListUsageWarnings(ctx, tx, workspaceID)
		if err != nil {
			return err
		}
		rows, err := b.ListBillingInvoices(ctx, workspaceID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			result.Invoices = append(result.Invoices, Invoice{PeriodStart: row.PeriodStart, AmountMinor: row.AmountMinor, Currency: row.Currency})
		}
		return nil
	})
	return result, err
}
