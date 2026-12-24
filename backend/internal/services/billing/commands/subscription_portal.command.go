package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
)

func SubscriptionPortal(ctx context.Context, service *billing.Service, workspaceID, actorID uuid.UUID, session string) (payments.Checkout, error) {
	var result payments.Checkout
	provider, ok := service.Provider.(payments.Subscriptions)
	if !ok {
		return result, appErrors.ErrUnavailable
	}
	var customer string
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
		err = tx.QueryRow(ctx, `SELECT provider_customer_id FROM fixed_subscriptions
			WHERE workspace_id=$1 AND provider_customer_id IS NOT NULL ORDER BY created_at DESC LIMIT 1`, workspaceID).Scan(&customer)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		return err
	})
	if err != nil {
		return result, err
	}
	result, err = provider.CreateSubscriptionPortal(ctx, customer)
	if err != nil {
		return payments.Checkout{}, appErrors.ErrUnavailable
	}
	return result, nil
}
