package bachs

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"fenlow/backend/internal/payments"
)

func (c *Client) CreateSubscriptionPortal(ctx context.Context, customer string) (payments.Checkout, error) {
	var result payments.Checkout
	if !strings.HasPrefix(customer, "cust_") || strings.ContainsAny(customer, "/?#%") {
		return result, ErrInvalid
	}
	var response struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := c.subscriptionRequest(ctx, http.MethodPost, "/v1/customers/"+url.PathEscape(customer)+"/portal-sessions", "", nil, &response); err != nil {
		return result, err
	}
	target, err := url.Parse(response.URL)
	if err != nil || target.Scheme != "https" || target.User != nil || target.Host != "portal.bachs.io" || response.ID == "" {
		return result, ErrInvalid
	}
	return payments.Checkout{ID: response.ID, URL: target.String(), Sandbox: c.sandbox}, nil
}
