package commands

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
)

const MaxRateMinorPerGB int64 = 1_000_000_000

func SetBillingPrice(ctx context.Context, service *administration.Service, actor uuid.UUID, currency string, rate int64, proof Proof) error {
	if (currency != "USD" && currency != "NGN") || rate <= 0 || rate > MaxRateMinorPerGB {
		return appErrors.ErrInvalid
	}
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if _, err := verifyStepUp(ctx, service, q, users, actor, constants.BillingManage, proof); err != nil {
			return err
		}
		count, err := billingdbgen.New(tx).SetBillingPrice(ctx, billingdbgen.SetBillingPriceParams{
			Currency: currency, Rate: rate, Actor: actor.String(),
		})
		if err != nil {
			return err
		}
		if count != 1 {
			return appErrors.ErrNotFound
		}
		return recordAction(ctx, service, q, tx, actor, "billing.price_updated", fmt.Sprintf("%s:%d", currency, rate), proof.Reason)
	})
}
