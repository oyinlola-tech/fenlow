package bachs

import (
	"encoding/json"
	"time"

	"fenlow/backend/internal/payments"
)

func (c *Client) ReadSubscriptionEvent(signature string, body []byte, now time.Time) (*payments.SubscriptionEvent, error) {
	if err := c.verifySignature(signature, body, now); err != nil {
		return nil, err
	}
	var event struct {
		ID        string          `json:"id"`
		Type      string          `json:"type"`
		CreatedAt time.Time       `json:"created_at"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, ErrInvalid
	}
	switch event.Type {
	case "customer.subscription.created", "customer.subscription.updated", "customer.subscription.deleted":
	default:
		return nil, nil
	}
	var sub struct {
		ID        string    `json:"subscription_id"`
		Product   string    `json:"product_id"`
		Status    string    `json:"status"`
		PeriodEnd time.Time `json:"current_period_end"`
		Customer  struct {
			ID string `json:"customer_id"`
		} `json:"customer"`
		Metadata struct {
			Reference string `json:"fenlow_intent_id"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(event.Data, &sub); err != nil || event.ID == "" || event.CreatedAt.IsZero() ||
		sub.ID == "" || sub.Product == "" || sub.Customer.ID == "" || sub.Metadata.Reference == "" || sub.PeriodEnd.IsZero() {
		return nil, ErrInvalid
	}
	return &payments.SubscriptionEvent{
		ID: event.ID, Reference: sub.Metadata.Reference, SubscriptionID: sub.ID,
		CustomerID: sub.Customer.ID, ProductID: sub.Product, Status: sub.Status,
		PeriodEnd: sub.PeriodEnd, UpdatedAt: event.CreatedAt,
	}, nil
}
