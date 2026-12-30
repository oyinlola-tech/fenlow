package signup

import (
	"errors"
	"strings"
	"unicode"

	"fenlow/backend/internal/configs"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/validators"
)

var errDisposableDomain = errors.New("disposable domain")

func EmailRejectionReason(err error) string {
	if errors.Is(err, errDisposableDomain) {
		return "email_disposable_domain"
	}
	return "email_invalid"
}

func ValidateEmail(value string, policy configs.SignupPolicy) error {
	email, err := validators.Email(value)
	if err != nil {
		return err
	}
	_, domain, ok := strings.Cut(email, "@")
	if !ok || !strings.Contains(domain, ".") {
		return appErrors.ErrInvalid
	}
	for _, label := range strings.Split(domain, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return appErrors.ErrInvalid
		}
		for _, r := range label {
			if !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '-' {
				return appErrors.ErrInvalid
			}
		}
	}
	for {
		if _, blocked := policy.DisposableDomains[domain]; blocked {
			return errDisposableDomain
		}
		_, parent, found := strings.Cut(domain, ".")
		if !found || !strings.Contains(parent, ".") {
			break
		}
		domain = parent
	}
	return nil
}
