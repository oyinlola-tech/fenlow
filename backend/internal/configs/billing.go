package configs

import (
	"fmt"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/payments/providers/bachs"
	"fenlow/backend/internal/services/billing"
	"os"
	"strconv"
)

func LoadBilling() (billing.Settings, payments.Provider, error) {
	key, secret := os.Getenv("BACHS_API_KEY"), os.Getenv("BACHS_WEBHOOK_SECRET")
	currency := os.Getenv("FENLOW_BILLING_CURRENCY")
	var settings billing.Settings
	if key == "" && secret == "" && currency == "" {
		return settings, nil, nil
	}
	if currency != "NGN" && currency != "USD" {
		return settings, nil, fmt.Errorf("FENLOW_BILLING_CURRENCY must be NGN or USD")
	}
	settings.Currency = currency
	fields := []struct {
		name string
		value *int64
	}{
		{"FENLOW_FIXED_BYTES", &settings.FixedBytes},
		{"FENLOW_FIXED_PRICE_MINOR", &settings.FixedPriceMinor},
		{"FENLOW_PAYG_MAX_BYTES", &settings.PaygMaxBytes},
		{"FENLOW_PAYG_RATE_MINOR_PER_GB", &settings.RateMinorPerGB},
		{"FENLOW_PAYG_MONTHLY_CAP_MINOR", &settings.MonthlyCapMinor},
	}
	for _, field := range fields {
		value, err := strconv.ParseInt(os.Getenv(field.name), 10, 64)
		if err != nil || value <= 0 {
			return settings, nil, fmt.Errorf("%s must be a positive integer", field.name)
		}
		*field.value = value
	}
	provider, err := bachs.New(key, secret)
	return settings, provider, err
}
