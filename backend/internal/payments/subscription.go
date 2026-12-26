package payments

import (
	"context"
	"time"
)

type SubscriptionCheckoutRequest struct {
	Reference   string
	Email       string
	ProductID   string
	AmountMinor int64
	SuccessURL  string
}

type SubscriptionEvent struct {
	ID             string
	Reference      string
	SubscriptionID string
	CustomerID     string
	ProductID      string
	Currency       string
	AmountMinor    int64
	Status         string
	PeriodEnd      time.Time
	UpdatedAt      time.Time
}

type Subscriptions interface {
	CreateSubscriptionCheckout(context.Context, SubscriptionCheckoutRequest) (Checkout, error)
	ReadSubscriptionEvent(context.Context, string, []byte, time.Time) (*SubscriptionEvent, error)
	CreateSubscriptionPortal(context.Context, string) (Checkout, error)
}
