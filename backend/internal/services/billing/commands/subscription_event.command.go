package commands

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
)

func ApplySubscriptionEvent(ctx context.Context, service *billing.Service, event payments.SubscriptionEvent) error {
	id, err := uuid.Parse(event.Reference)
	if err != nil || event.SubscriptionID == "" || event.CustomerID == "" || event.UpdatedAt.IsZero() {
		return appErrors.ErrInvalid
	}
	switch event.Status {
	case "active", "past_due", "canceled", "unpaid":
	default:
		return appErrors.ErrInvalid
	}
	return service.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		var workspace, actor uuid.UUID
		if err := tx.QueryRow(ctx, "SELECT workspace_id,actor_id FROM fixed_subscriptions WHERE id=$1", id).Scan(&workspace, &actor); err != nil {
			return err
		}
		if _, err := q.LockWorkspace(ctx, workspace); err != nil {
			return err
		}
		var product, subscription, previousStatus string
		var last *time.Time
		var amount, capacity, rate int64
		if err := tx.QueryRow(ctx, `SELECT product_id,COALESCE(provider_subscription_id,''),status,last_event_at,
			amount_minor,max_bytes,rate_minor_per_gb FROM fixed_subscriptions WHERE id=$1 FOR UPDATE`, id).
			Scan(&product, &subscription, &previousStatus, &last, &amount, &capacity, &rate); err != nil {
			return err
		}
		if product != event.ProductID || event.Currency != "USD" || event.AmountMinor != amount || (subscription != "" && subscription != event.SubscriptionID) {
			return appErrors.ErrInvalid
		}
		if last != nil && !event.UpdatedAt.After(*last) {
			return nil
		}
		if event.Status == "active" {
			if !event.PeriodEnd.After(time.Now().UTC()) {
				return appErrors.ErrInvalid
			}
			var conflicting bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM billing_accounts WHERE workspace_id=$1
				AND (mode <> 'fixed' OR currency <> 'USD'))`, workspace).Scan(&conflicting); err != nil {
				return err
			}
			if conflicting {
				return appErrors.ErrConflict
			}
			if _, err := tx.Exec(ctx, `INSERT INTO billing_accounts(workspace_id,mode,currency,max_bytes,rate_minor_per_gb,monthly_cap_minor,paid_until)
				VALUES ($1,'fixed','USD',$2,$3,$4,$5) ON CONFLICT (workspace_id) DO UPDATE SET
				max_bytes=EXCLUDED.max_bytes,rate_minor_per_gb=EXCLUDED.rate_minor_per_gb,
				monthly_cap_minor=EXCLUDED.monthly_cap_minor,paid_until=EXCLUDED.paid_until,updated_at=now()`,
				workspace, capacity, rate, amount, event.PeriodEnd); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE fixed_subscriptions SET status=$2,provider_subscription_id=$3,
			provider_customer_id=$4,last_event_at=$5 WHERE id=$1`, id, event.Status, event.SubscriptionID, event.CustomerID, event.UpdatedAt)
		if err != nil {
			return err
		}
		if previousStatus != event.Status {
			return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{
				WorkspaceID: workspace, ActorID: actor, Action: "billing.subscription_" + event.Status,
			})
		}
		return nil
	})
}
