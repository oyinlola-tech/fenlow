package bachs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"fenlow/backend/internal/payments"
)

func (c *Client) subscriptionRequest(ctx context.Context, method, path, key string, payload any, result any) error {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bachs subscription request returned status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(result)
}

func (c *Client) CreateSubscriptionCheckout(ctx context.Context, input payments.SubscriptionCheckoutRequest) (payments.Checkout, error) {
	var result payments.Checkout
	if !strings.HasPrefix(input.ProductID, "prod_") || strings.ContainsAny(input.ProductID, "/?#%") ||
		input.Reference == "" || input.Email == "" || input.AmountMinor <= 0 {
		return result, ErrInvalid
	}
	var product struct {
		ID     string          `json:"id"`
		Status string          `json:"status"`
		Trial  json.RawMessage `json:"trial_period"`
		Price  struct {
			Currency string `json:"currency"`
			Amount   string `json:"amount"`
			Type     string `json:"price_type"`
		} `json:"price"`
		Cycle struct {
			Interval  string `json:"interval"`
			Frequency int    `json:"frequency"`
		} `json:"billing_cycle"`
	}
	if err := c.subscriptionRequest(ctx, http.MethodGet, "/v1/products/"+url.PathEscape(input.ProductID), "", nil, &product); err != nil {
		return result, err
	}
	amount, err := minorUnits(product.Price.Amount)
	if err != nil || product.ID != input.ProductID || product.Status != "active" || product.Price.Type != "fixed" ||
		len(product.Trial) > 0 && string(product.Trial) != "null" || product.Price.Currency != "USD" || amount != input.AmountMinor || product.Cycle.Interval != "month" || product.Cycle.Frequency != 1 {
		return result, ErrInvalid
	}
	payload := map[string]any{
		"product_cart":     []map[string]any{{"product_id": input.ProductID, "quantity": 1}},
		"customer":         map[string]string{"email": input.Email},
		"billing_currency": "USD",
		"metadata":         map[string]string{"fenlow_intent_id": input.Reference},
		"success_url":      input.SuccessURL,
	}
	var checkout struct {
		ID  string `json:"checkout_id"`
		URL string `json:"checkout_url"`
	}
	if err := c.subscriptionRequest(ctx, http.MethodPost, "/v1/checkout-sessions", input.Reference, payload, &checkout); err != nil {
		return result, err
	}
	target, err := url.Parse(checkout.URL)
	if err != nil || target.Scheme != "https" || target.User != nil ||
		(target.Host != "checkout.bachs.io" && (!c.sandbox || target.Host != "sandbox-checkout.bachs.io")) || checkout.ID == "" {
		return result, ErrInvalid
	}
	return payments.Checkout{ID: checkout.ID, URL: target.String(), Sandbox: c.sandbox}, nil
}
