package queries

import (
	"context"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/billingdbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
)

type BillingPrice struct {
	Currency string `json:"currency"`
	Rate     *int64 `json:"rateMinorPerGb"`
}

func BillingPrices(ctx context.Context, service *administration.Service, principal administration.Principal) ([]BillingPrice, error) {
	if !principal.Has(constants.BillingRead) && !principal.Has(constants.BillingManage) {
		return nil, appErrors.ErrForbidden
	}
	rows, err := billingdbgen.New(service.Store.Pool).ListBillingPrices(ctx)
	if err != nil {
		return nil, err
	}
	prices := make([]BillingPrice, 0, len(rows))
	for _, row := range rows {
		price := BillingPrice{Currency: row.Currency}
		if row.RateMinorPerGb.Valid {
			rate := row.RateMinorPerGb.Int64
			price.Rate = &rate
		}
		prices = append(prices, price)
	}
	return prices, nil
}
