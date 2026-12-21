package commands

import (
	"context"
	"errors"
	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func CreateCheckout(ctx context.Context, service *billing.Service, workspaceID, actorID uuid.UUID, purpose string) (payments.Checkout, error) {
	var result payments.Checkout
	if service == nil || service.Provider == nil {
		return result, appErrors.Unavailable
	}
	settings := service.Settings
	var amount, maxBytes, rate, cap int64
	switch purpose {
	case "fixed":
		amount, maxBytes, cap = settings.FixedPriceMinor, settings.FixedBytes, settings.FixedPriceMinor
	case "topup":
		amount, maxBytes, rate, cap = settings.MonthlyCapMinor, settings.PaygMaxBytes, settings.RateMinorPerGB, settings.MonthlyCapMinor
	default:
		return result, appErrors.Invalid
	}
	intentID := uuid.New()
	var email string
	err := service.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.Forbidden
		} else if err != nil {
			return err
		}
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && member.Role != "owner") {
			return appErrors.Forbidden
		}
		if err != nil { return err }
		b := billingdbgen.New(tx)
		account, err := b.GetBillingAccount(ctx, workspaceID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) { return err }
		if err == nil {
			expected := "payg"
			if purpose == "fixed" { expected = "fixed" }
			if account.Mode != expected || account.Currency != settings.Currency { return appErrors.Conflict }
			maxBytes, rate, cap = account.MaxBytes, account.RateMinorPerGb, account.MonthlyCapMinor
		}
		user, err := q.GetUserByID(ctx, actorID)
		if err != nil { return err }
		email = user.Email
		return b.CreatePaymentIntent(ctx, billingdbgen.CreatePaymentIntentParams{
			ID: intentID, WorkspaceID: workspaceID, ActorID: actorID, Purpose: purpose,
			AmountMinor: amount, Currency: settings.Currency, MaxBytes: maxBytes,
			RateMinorPerGb: rate, MonthlyCapMinor: cap,
		})
	})
	if err != nil { return result, err }
	result, err = service.Provider.CreateCheckout(ctx, payments.CheckoutRequest{
		Reference: intentID.String(), Email: email, Currency: settings.Currency,
		AmountMinor: amount, SuccessURL: service.SuccessURL,
	})
	if err != nil { return payments.Checkout{}, appErrors.Unavailable }
	if err := billingdbgen.New(service.Store.Pool).SetCheckoutID(ctx, billingdbgen.SetCheckoutIDParams{ID: intentID, ProviderCheckoutID: result.ID}); err != nil {
		return payments.Checkout{}, err
	}
	return result, nil
}
