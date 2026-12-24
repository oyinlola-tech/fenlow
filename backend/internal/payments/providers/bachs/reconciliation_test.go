package bachs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadCheckout(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		paid    bool
		ended   bool
		invalid bool
	}{
		{"paid", `{"checkout_id":"chk_test","status":"completed","payment_status":"paid","reference":"ref","currency":"NGN","amount":"1200.50"}`, true, false, false},
		{"open", `{"checkout_id":"chk_test","status":"open"}`, false, false, false},
		{"expired", `{"checkout_id":"chk_test","status":"expired"}`, false, true, false},
		{"wrong session", `{"checkout_id":"chk_other","status":"completed","payment_status":"paid"}`, false, false, true},
		{"bad amount", `{"checkout_id":"chk_test","status":"completed","payment_status":"paid","reference":"ref","currency":"NGN","amount":"NaN"}`, false, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/checkout-sessions/chk_test" || r.Header.Get("Authorization") != "Bearer test" {
					t.Error("unexpected request")
				}
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			client := &Client{base: server.URL, key: "test", http: server.Client()}
			result, err := client.ReadCheckout(context.Background(), "chk_test")
			if (err != nil) != tc.invalid || (result.Paid != nil) != tc.paid || result.Ended != tc.ended {
				t.Fatalf("unexpected result: %+v, %v", result, err)
			}
			if result.Paid != nil && result.Paid.AmountMinor != 120050 {
				t.Fatal("incorrect minor units")
			}
		})
	}
}
