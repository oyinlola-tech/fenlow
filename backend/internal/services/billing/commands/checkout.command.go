package commands

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
)

func CreateCheckout(ctx context.Context, service *billing.Service, workspaceID, actorID uuid.UUID, purpose, country, session string) (payments.Checkout, error) {
	var result payments.Checkout
	if service == nil || service.Provider == nil {
		return result, appErrors.ErrUnavailable
	}
	currency, err := billing.CurrencyForCountry(country)
	if err != nil {
		return result, err
	}
	settings := service.Settings
	var amount, maxBytes, rate, cap int64
	if purpose != "fixed" && purpose != "topup" {
		return result, appErrors.ErrInvalid
	}
	intentID := uuid.New()
	var email string
	err = service.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		b := billingdbgen.New(tx)
		subscriptionOpen, err := b.HasOpenFixedSubscription(ctx, workspaceID)
		if err != nil {
			return err
		}
		if subscriptionOpen {
			return appErrors.ErrConflict
		}
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && member.Role != "owner") {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		if err := billing.RequireSensitiveSession(ctx, tx, actorID, session); err != nil {
			return err
		}
		if err := b.EnsureWorkspaceBillingCountry(ctx, billingdbgen.EnsureWorkspaceBillingCountryParams{
			WorkspaceID: workspaceID, Country: strings.ToUpper(strings.TrimSpace(country)), Currency: currency,
		}); err != nil {
			return err
		}
		billingCountry, err := b.GetWorkspaceBillingCountry(ctx, workspaceID)
		if err != nil {
			return err
		}
		if billingCountry.Currency != currency {
			return appErrors.ErrConflict
		}
		settings, err = billing.Price(ctx, tx, settings, currency)
		if err != nil {
			return err
		}
		if purpose == "fixed" {
			amount, maxBytes, rate, cap = settings.FixedPriceMinor, settings.FixedBytes, settings.RateMinorPerGB, settings.FixedPriceMinor
		} else {
			amount, maxBytes, rate, cap = settings.MonthlyCapMinor, settings.PaygMaxBytes, settings.RateMinorPerGB, settings.MonthlyCapMinor
		}
		account, err := b.GetBillingAccount(ctx, workspaceID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil {
			expected := "payg"
			if purpose == "fixed" {
				expected = "fixed"
			}
			if account.Mode != expected || account.Currency != currency {
				return appErrors.ErrConflict
			}
			maxBytes, rate, cap = account.MaxBytes, account.RateMinorPerGb, account.MonthlyCapMinor
			if purpose == "fixed" {
				amount = cap
			} else {
				amount = cap
			}
		}
		user, err := q.GetUserByID(ctx, actorID)
		if err != nil {
			return err
		}
		email = user.Email
		return b.CreatePaymentIntent(ctx, billingdbgen.CreatePaymentIntentParams{
			ID: intentID, WorkspaceID: workspaceID, ActorID: actorID, Purpose: purpose,
			AmountMinor: amount, Currency: settings.Currency, MaxBytes: maxBytes,
			RateMinorPerGb: rate, MonthlyCapMinor: cap,
		})
	})
	if err != nil {
		return result, err
	}
	result, err = service.Provider.CreateCheckout(ctx, payments.CheckoutRequest{
		Reference: intentID.String(), Email: email, Currency: settings.Currency,
		AmountMinor: amount, SuccessURL: service.SuccessURL,
	})
	if err != nil {
		return payments.Checkout{}, appErrors.ErrUnavailable
	}
	if err := billingdbgen.New(service.Store.Pool).SetCheckoutID(ctx, billingdbgen.SetCheckoutIDParams{ID: intentID, ProviderCheckoutID: result.ID}); err != nil {
		return payments.Checkout{}, err
	}
	return result, nil
}
