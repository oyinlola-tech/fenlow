package queries

import (
	"context"

	"fenlow/backend/internal/constants"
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
	rows, err := service.Store.Pool.Query(ctx, "SELECT currency,rate_minor_per_gb FROM billing_prices ORDER BY currency")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	prices := []BillingPrice{}
	for rows.Next() {
		var price BillingPrice
		if err := rows.Scan(&price.Currency, &price.Rate); err != nil {
			return nil, err
		}
		prices = append(prices, price)
	}
	return prices, rows.Err()
}
