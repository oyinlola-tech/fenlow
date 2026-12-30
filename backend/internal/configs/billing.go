package configs

import (
	"fmt"
	"os"
	"strconv"

	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/payments/providers/bachs"
	"fenlow/backend/internal/services/billing"
)

func LoadBilling() (billing.Settings, payments.Provider, error) {
	key, secret := os.Getenv("BACHS_API_KEY"), os.Getenv("BACHS_WEBHOOK_SECRET")
	var settings billing.Settings
	if key == "" && secret == "" {
		return settings, nil, nil
	}
	settings.Currency = "USD"
	fields := []struct {
		name  string
		value *int64
	}{
		{"FENLOW_FIXED_BYTES", &settings.FixedBytes},
		{"FENLOW_PAYG_MAX_BYTES", &settings.PaygMaxBytes},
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
