package bachs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"fenlow/backend/internal/payments"
)

func TestCreateCheckoutResponseReference(t *testing.T) {
	for _, tc := range []struct {
		name      string
		reference string
		valid     bool
	}{
		{"omitted", "", true},
		{"matching", "intent-123", true},
		{"mismatched", "other-intent", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v1/checkout-sessions" ||
					r.Header.Get("Idempotency-Key") != "intent-123" {
					t.Error("unexpected checkout request")
				}
				var input struct {
					Reference string `json:"reference"`
					Pricing   struct {
						Currency string `json:"currency"`
						Amount   string `json:"amount"`
					} `json:"pricing"`
				}
				if json.NewDecoder(r.Body).Decode(&input) != nil ||
					input.Reference != "intent-123" || input.Pricing.Currency != "USD" || input.Pricing.Amount != "1.25" {
					t.Error("invalid checkout payload")
				}
				response := map[string]string{
					"checkout_id": "chk_test", "checkout_url": "https://checkout.bachs.io/c/test",
				}
				if tc.reference != "" {
					response["reference"] = tc.reference
				}
				_ = json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()
			client := &Client{key: "test", base: server.URL, http: server.Client()}
			result, err := client.CreateCheckout(context.Background(), payments.CheckoutRequest{
				Reference: "intent-123", Email: "test@example.com", Currency: "USD",
				AmountMinor: 125, SuccessURL: "https://example.com/billing",
			})
			if (err == nil) != tc.valid {
				t.Fatalf("unexpected checkout result: valid=%t", err == nil)
			}
			if tc.valid && result.ID != "chk_test" {
				t.Fatal("checkout ID missing")
			}
		})
	}
}
