package commands

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
)

func StartSubscription(ctx context.Context, service *billing.Service, workspaceID, actorID uuid.UUID, country, session string) (payments.Checkout, error) {
	var result payments.Checkout
	provider, ok := service.Provider.(payments.Subscriptions)
	if !ok || service.SubscriptionProductUSD == "" {
		return result, appErrors.ErrUnavailable
	}
	var input payments.SubscriptionCheckoutRequest
	var pendingCheckout string
	err := service.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); err != nil {
			return err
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
		currency, err := billing.CurrencyForCountry(country)
		if err != nil || currency != "USD" {
			return appErrors.ErrInvalid
		}
		if _, err := tx.Exec(ctx, `INSERT INTO workspace_billing_countries(workspace_id,country,currency)
			VALUES ($1,$2,$3) ON CONFLICT (workspace_id) DO NOTHING`, workspaceID, strings.ToUpper(strings.TrimSpace(country)), currency); err != nil {
			return err
		}
		var savedCurrency string
		if err := tx.QueryRow(ctx, "SELECT currency FROM workspace_billing_countries WHERE workspace_id=$1", workspaceID).Scan(&savedCurrency); err != nil {
			return err
		}
		if savedCurrency != currency {
			return appErrors.ErrConflict
		}
		var id uuid.UUID
		var status, product string
		var amount int64
		err = tx.QueryRow(ctx, `SELECT id,status,product_id,amount_minor,provider_checkout_id FROM fixed_subscriptions
			WHERE workspace_id=$1 AND status IN ('pending','active','past_due') FOR UPDATE`, workspaceID).Scan(&id, &status, &product, &amount, &pendingCheckout)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && status != "pending" {
			return appErrors.ErrConflict
		}
		if errors.Is(err, pgx.ErrNoRows) {
			var active bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM billing_accounts WHERE workspace_id=$1
				AND (mode <> 'fixed' OR paid_until > now()))`, workspaceID).Scan(&active); err != nil {
				return err
			}
			if active {
				return appErrors.ErrConflict
			}
			settings, err := billing.Price(ctx, tx, service.Settings, currency)
			if err != nil {
				return err
			}
			id, product, amount = uuid.New(), service.SubscriptionProductUSD, settings.FixedPriceMinor
			if _, err := tx.Exec(ctx, `INSERT INTO fixed_subscriptions
				(id,workspace_id,actor_id,product_id,currency,amount_minor,max_bytes,rate_minor_per_gb,status)
				VALUES ($1,$2,$3,$4,'USD',$5,$6,$7,'pending')`, id, workspaceID, actorID, product, amount, settings.FixedBytes, settings.RateMinorPerGB); err != nil {
				return err
			}
		}
		user, err := q.GetUserByID(ctx, actorID)
		if err != nil {
			return err
		}
		input = payments.SubscriptionCheckoutRequest{Reference: id.String(), Email: user.Email, ProductID: product, AmountMinor: amount, SuccessURL: service.SuccessURL}
		return nil
	})
	if err != nil {
		return result, err
	}
	if pendingCheckout != "" {
		reader, ok := service.Provider.(payments.CheckoutReader)
		if !ok {
			return result, appErrors.ErrUnavailable
		}
		state, err := reader.ReadCheckout(ctx, pendingCheckout)
		if err != nil {
			return result, appErrors.ErrUnavailable
		}
		if state.Ended {
			tag, err := service.Store.Pool.Exec(ctx, `UPDATE fixed_subscriptions SET status='abandoned'
				WHERE id=$1 AND status='pending' AND provider_checkout_id=$2`, input.Reference, pendingCheckout)
			if err != nil {
				return result, err
			}
			if tag.RowsAffected() != 1 {
				return result, appErrors.ErrConflict
			}
			return StartSubscription(ctx, service, workspaceID, actorID, country, session)
		}
	}
	result, err = provider.CreateSubscriptionCheckout(ctx, input)
	if err != nil {
		return payments.Checkout{}, appErrors.ErrUnavailable
	}
	tag, err := service.Store.Pool.Exec(ctx, `UPDATE fixed_subscriptions SET provider_checkout_id=$2
		WHERE id=$1 AND (provider_checkout_id='' OR provider_checkout_id=$2)`, input.Reference, result.ID)
	if err != nil {
		return payments.Checkout{}, err
	}
	if tag.RowsAffected() != 1 {
		return payments.Checkout{}, appErrors.ErrConflict
	}
	return result, nil
}
