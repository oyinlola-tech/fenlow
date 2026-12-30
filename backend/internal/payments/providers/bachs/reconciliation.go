package bachs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"fenlow/backend/internal/payments"
)

func (c *Client) ReadCheckout(ctx context.Context, id string) (payments.CheckoutStatus, error) {
	var result payments.CheckoutStatus
	if !strings.HasPrefix(id, "chk_") || strings.ContainsAny(id, "/?#%") {
		return result, ErrInvalid
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/v1/checkout-sessions/"+url.PathEscape(id), nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		return result, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("bachs checkout lookup returned status %d", resp.StatusCode)
	}
	var session struct {
		ID        string `json:"checkout_id"`
		Status    string `json:"status"`
		Payment   string `json:"payment_status"`
		Reference string `json:"reference"`
		Currency  string `json:"currency"`
		Amount    string `json:"amount"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&session); err != nil {
		return result, err
	}
	if session.ID != id {
		return result, ErrInvalid
	}
	if session.Status == "completed" && session.Payment == "paid" {
		amount, err := minorUnits(session.Amount)
		if err != nil || amount <= 0 || session.Reference == "" || (session.Currency != "USD" && session.Currency != "NGN") {
			return result, ErrInvalid
		}
		result.Paid = &payments.PaidEvent{ID: "reconcile:" + id, CheckoutID: id, Reference: session.Reference, Currency: session.Currency, AmountMinor: amount}
	} else if session.Status == "expired" || session.Status == "cancelled" {
		result.Ended = true
	}
	return result, nil
}
