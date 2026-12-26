package bachs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fenlow/backend/internal/payments"
)

var ErrInvalid = errors.New("invalid payment request or response")

type Client struct {
	key           string
	webhookSecret string
	base          string
	sandbox       bool
	http          *http.Client
}

func New(key, webhookSecret string) (*Client, error) {
	if webhookSecret == "" {
		return nil, ErrInvalid
	}
	base := ""
	sandbox := false
	switch {
	case strings.HasPrefix(key, "sk_sandbox_"):
		base = "https://sandbox-api.bachs.io"
		sandbox = true
	case strings.HasPrefix(key, "sk_live_"):
		base = "https://api.bachs.io"
	default:
		return nil, ErrInvalid
	}
	return &Client{key: key, webhookSecret: webhookSecret, base: base, sandbox: sandbox,
		http: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (c *Client) CreateCheckout(ctx context.Context, input payments.CheckoutRequest) (payments.Checkout, error) {
	if input.AmountMinor <= 0 || (input.Currency != "NGN" && input.Currency != "USD") || input.Reference == "" {
		return payments.Checkout{}, ErrInvalid
	}
	payload := map[string]any{
		"pricing": map[string]string{
			"currency": input.Currency, "amount": fmt.Sprintf("%d.%02d", input.AmountMinor/100, input.AmountMinor%100),
		},
		"success_url": input.SuccessURL, "reference": input.Reference,
		"customer": map[string]string{"email": input.Email},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return payments.Checkout{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/v1/checkout-sessions", bytes.NewReader(raw))
	if err != nil {
		return payments.Checkout{}, err
	}
	request.Header.Set("Authorization", "Bearer "+c.key)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", input.Reference)
	response, err := c.http.Do(request)
	if err != nil {
		return payments.Checkout{}, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return payments.Checkout{}, fmt.Errorf("bachs checkout returned status %d", response.StatusCode)
	}
	var result struct {
		ID        string `json:"checkout_id"`
		URL       string `json:"checkout_url"`
		Reference string `json:"reference"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return payments.Checkout{}, err
	}
	target, err := url.Parse(result.URL)
	if err != nil || target.Scheme != "https" || target.User != nil ||
		(target.Host != "checkout.bachs.io" && (!c.sandbox || target.Host != "sandbox-checkout.bachs.io")) ||
		result.ID == "" || (result.Reference != "" && result.Reference != input.Reference) {
		return payments.Checkout{}, ErrInvalid
	}
	return payments.Checkout{ID: result.ID, URL: target.String(), Sandbox: c.sandbox}, nil
}
