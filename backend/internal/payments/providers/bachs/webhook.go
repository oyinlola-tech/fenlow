package bachs

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"fenlow/backend/internal/payments"
)

func minorUnits(value string) (int64, error) {
	parts := strings.Split(value, ".")
	if len(parts) > 2 || len(parts[0]) == 0 || len(parts[0]) > 14 {
		return 0, ErrInvalid
	}
	fraction := "00"
	if len(parts) == 2 {
		if len(parts[1]) == 0 || len(parts[1]) > 2 {
			return 0, ErrInvalid
		}
		fraction = (parts[1] + "00")[:2]
	}
	digits := parts[0] + fraction
	for _, ch := range digits {
		if ch < '0' || ch > '9' {
			return 0, ErrInvalid
		}
	}
	return strconv.ParseInt(digits, 10, 64)
}

func (c *Client) verifySignature(signature string, body []byte, now time.Time) error {
	var timestamp string
	var signatures []string
	for _, field := range strings.Split(signature, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(field), "=")
		if !ok {
			return ErrInvalid
		}
		switch key {
		case "t":
			if timestamp != "" {
				return ErrInvalid
			}
			timestamp = value
		case "v1":
			signatures = append(signatures, value)
		}
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || seconds < now.Add(-5*time.Minute).Unix() || seconds > now.Add(5*time.Minute).Unix() {
		return ErrInvalid
	}
	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	expected := mac.Sum(nil)
	valid := false
	for _, signature := range signatures {
		provided, err := hex.DecodeString(signature)
		if err == nil && hmac.Equal(provided, expected) {
			valid = true
		}
	}
	if !valid {
		return ErrInvalid
	}
	return nil
}

func (c *Client) VerifyEvent(signature string, body []byte, now time.Time) (payments.PaidEvent, bool, error) {
	var empty payments.PaidEvent
	if err := c.verifySignature(signature, body, now); err != nil {
		return empty, false, err
	}
	var event struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		Data struct {
			Mode          string `json:"mode"`
			CheckoutID    string `json:"checkout_id"`
			PaymentStatus string `json:"payment_status"`
			Amount        string `json:"amount"`
			Currency      string `json:"currency"`
			Reference     string `json:"reference"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return empty, false, ErrInvalid
	}
	if event.Type != "checkout.completed" || event.Data.PaymentStatus != "paid" || (event.Data.Mode != "" && event.Data.Mode != "payment") {
		return empty, false, nil
	}
	amount, err := minorUnits(event.Data.Amount)
	if err != nil || amount <= 0 || event.ID == "" || event.Data.CheckoutID == "" || event.Data.Reference == "" {
		return empty, false, ErrInvalid
	}
	return payments.PaidEvent{ID: event.ID, CheckoutID: event.Data.CheckoutID, Reference: event.Data.Reference,
		Currency: event.Data.Currency, AmountMinor: amount}, true, nil
}
