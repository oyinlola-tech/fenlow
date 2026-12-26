package billing

import (
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/repositories"
)

type Settings struct {
	Currency        string
	FixedBytes      int64
	FixedPriceMinor int64
	PaygMaxBytes    int64
	RateMinorPerGB  int64
	MonthlyCapMinor int64
}

type Service struct {
	Store                  *repositories.Store
	Provider               payments.Provider
	Settings               Settings
	SuccessURL             string
	SubscriptionProductUSD string
}
