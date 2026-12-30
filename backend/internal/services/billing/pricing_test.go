package billing

import "testing"

func TestCurrencyForCountry(t *testing.T) {
	for _, tc := range []struct{ country, currency string }{
		{"NG", "NGN"}, {" ng ", "NGN"}, {"US", "USD"}, {"GB", "USD"}, {"GH", "USD"},
	} {
		got, err := CurrencyForCountry(tc.country)
		if err != nil || got != tc.currency {
			t.Errorf("%q: got %q, %v", tc.country, got, err)
		}
	}
	for _, country := range []string{"", "XX", "Nigeria"} {
		if _, err := CurrencyForCountry(country); err == nil {
			t.Errorf("accepted invalid country %q", country)
		}
	}
}
