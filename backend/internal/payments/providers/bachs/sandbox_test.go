package bachs

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/payments"
)

func TestBachsSandboxCheckout(t *testing.T) {
	if os.Getenv("FENLOW_RUN_BACHS_SANDBOX") != "1" {
		t.Skip("requires an explicitly configured Bachs sandbox")
	}
	key := os.Getenv("BACHS_API_KEY")
	if !strings.HasPrefix(key, "sk_sandbox_") {
		t.Fatal("a sandbox key is required")
	}
	client, err := New(key, os.Getenv("BACHS_WEBHOOK_SECRET"))
	if err != nil {
		t.Fatal("invalid sandbox configuration")
	}
	email, success := os.Getenv("BACHS_SANDBOX_EMAIL"), os.Getenv("BACHS_SANDBOX_SUCCESS_URL")
	if email == "" || !strings.HasPrefix(success, "https://") {
		t.Fatal("sandbox email and public HTTPS return URL are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	input := payments.CheckoutRequest{
		Reference: uuid.NewString(), Email: email, Currency: "USD", AmountMinor: 100,
		SuccessURL: success,
	}
	checkout, err := client.CreateCheckout(ctx, input)
	if err != nil || !checkout.Sandbox || checkout.ID == "" {
		t.Fatal("sandbox checkout creation failed")
	}
	repeated, err := client.CreateCheckout(ctx, input)
	if err != nil || repeated.ID != checkout.ID {
		t.Fatal("sandbox checkout idempotency failed")
	}
	status, err := client.ReadCheckout(ctx, checkout.ID)
	if err != nil || status.Paid != nil || status.Ended {
		t.Fatal("sandbox checkout lookup failed")
	}
}
