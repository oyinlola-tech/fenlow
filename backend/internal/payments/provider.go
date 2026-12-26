package payments

import (
	"context"
	"time"
)

type CheckoutRequest struct {
	Reference   string
	Email       string
	Currency    string
	AmountMinor int64
	SuccessURL  string
}

type Checkout struct {
	ID      string
	URL     string
	Sandbox bool
}

type PaidEvent struct {
	ID          string
	CheckoutID  string
	Reference   string
	Currency    string
	AmountMinor int64
}

type Provider interface {
	CreateCheckout(context.Context, CheckoutRequest) (Checkout, error)
	VerifyEvent(string, []byte, time.Time) (PaidEvent, bool, error)
}
