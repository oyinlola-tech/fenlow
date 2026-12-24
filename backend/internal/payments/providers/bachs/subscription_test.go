package bachs

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fenlow/backend/internal/payments"
)

func TestSubscriptionCheckoutValidatesProduct(t *testing.T) {
	for _, price := range []string{"12.00", "13.00"} {
		t.Run(price, func(t *testing.T) {
			created := false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/v1/products/prod_test":
					_, _ = fmt.Fprintf(w, `{"id":"prod_test","status":"active","price":{"currency":"USD","amount":%q,"price_type":"fixed"},"billing_cycle":{"interval":"month","frequency":1},"trial_period":null}`, price)
				case "/v1/checkout-sessions":
					created = true
					if r.Header.Get("Idempotency-Key") != "intent" {
						t.Error("missing idempotency key")
					}
					_, _ = fmt.Fprint(w, `{"checkout_id":"chk_test","checkout_url":"https://checkout.bachs.io/c/test"}`)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client := &Client{base: server.URL, key: "test", http: server.Client()}
			_, err := client.CreateSubscriptionCheckout(context.Background(), payments.SubscriptionCheckoutRequest{
				Reference: "intent", Email: "test@example.com", ProductID: "prod_test", AmountMinor: 1200,
			})
			if (err == nil) != (price == "12.00") || created != (price == "12.00") {
				t.Fatalf("unexpected result: created=%v err=%v", created, err)
			}
		})
	}
}

func TestSubscriptionEventSignatureRotation(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	body := []byte(fmt.Sprintf(`{"id":"evt_test","type":"customer.subscription.created","created_at":%q,"data":{"subscription_id":"sub_test","product_id":"prod_test","status":"active","currency":"USD","amount":"12.00","quantity":1,"collection_method":"charge_automatically","billing_cycle":{"interval":"month","frequency":1},"current_period_end":%q,"customer":{"customer_id":"cust_test"},"metadata":{"fenlow_intent_id":"intent"}}}`,
		now.Format(time.RFC3339), now.AddDate(0, 1, 0).Format(time.RFC3339)))
	timestamp := fmt.Sprint(now.Unix())
	mac := hmac.New(sha256.New, []byte("secret"))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	signature := "t=" + timestamp + ",v1=" + hex.EncodeToString(mac.Sum(nil)) + ",v1=00"
	client := &Client{webhookSecret: "secret"}
	event, err := client.ReadSubscriptionEvent(signature, body, now)
	if err != nil || event == nil || event.SubscriptionID != "sub_test" {
		t.Fatalf("unexpected event: %v %v", event, err)
	}
	if _, err := client.ReadSubscriptionEvent(signature, append(body, ' '), now); err == nil {
		t.Fatal("accepted modified body")
	}
}
