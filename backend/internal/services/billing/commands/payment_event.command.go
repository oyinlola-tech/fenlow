package commands

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
)

func ApplyPaidEvent(ctx context.Context, service *billing.Service, event payments.PaidEvent) error {
	id, err := uuid.Parse(event.Reference)
	if err != nil {
		return appErrors.ErrInvalid
	}
	return service.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		b := billingdbgen.New(tx)
		intent, err := b.GetPaymentIntent(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := q.LockWorkspace(ctx, intent.WorkspaceID); err != nil {
			return err
		}
		intent, err = b.GetPaymentIntent(ctx, id)
		if err != nil {
			return err
		}
		if intent.ProviderCheckoutID == "" {
			return appErrors.ErrUnavailable
		}
		if intent.ProviderCheckoutID != event.CheckoutID || intent.AmountMinor != event.AmountMinor || intent.Currency != event.Currency {
			return appErrors.ErrInvalid
		}
		if intent.Status == "paid" {
			return nil
		}
		account, err := b.GetBillingAccount(ctx, intent.WorkspaceID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		mode := "payg"
		if intent.Purpose == "fixed" {
			mode = "fixed"
		}
		if err == nil && (account.Mode != mode || account.Currency != intent.Currency) {
			return appErrors.ErrConflict
		}
		count, err := b.AddPaymentEvent(ctx, billingdbgen.AddPaymentEventParams{ProviderEventID: event.ID, IntentID: id})
		if err != nil {
			return err
		}
		if count == 0 {
			return appErrors.ErrConflict
		}
		until := time.Now().UTC()
		if mode == "fixed" {
			if account.PaidUntil.After(until) {
				until = account.PaidUntil
			}
			until = until.AddDate(0, 1, 0)
		} else {
			until = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
		}
		if err := b.ActivateBillingAccount(ctx, billingdbgen.ActivateBillingAccountParams{
			WorkspaceID: intent.WorkspaceID, Mode: mode, Currency: intent.Currency,
			MaxBytes: intent.MaxBytes, RateMinorPerGb: intent.RateMinorPerGb,
			MonthlyCapMinor: intent.MonthlyCapMinor, PaidUntil: until,
		}); err != nil {
			return err
		}
		if mode == "payg" {
			if err := b.AddWalletEntry(ctx, billingdbgen.AddWalletEntryParams{
				WorkspaceID: intent.WorkspaceID, Currency: intent.Currency, DeltaMinor: intent.AmountMinor, Reference: "topup:" + id.String(),
			}); err != nil {
				return err
			}
		}
		if err := b.MarkPaymentPaid(ctx, id); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: intent.WorkspaceID, ActorID: intent.ActorID, Action: "billing.payment_verified"})
	})
}
