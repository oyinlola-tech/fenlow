package validators

import (
	"net/mail"
	"strings"

	appErrors "fenlow/backend/internal/errors"
)

func Email(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 254 {
		return "", appErrors.ErrInvalid
	}
	return value, nil
}

func Name(value string) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) < 2 || len(value) > 120 || strings.ContainsAny(value, "\r\n") {
		return "", appErrors.ErrInvalid
	}
	return value, nil
}

func Password(value string) error {
	if len(value) < 12 || len(value) > 128 {
		return appErrors.ErrInvalid
	}
	return nil
}
