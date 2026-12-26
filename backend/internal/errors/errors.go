package errors

import "errors"

var (
	ErrInvalid         = errors.New("invalid request")
	ErrUnauthenticated = errors.New("authentication required")
	ErrForbidden       = errors.New("access denied")
	ErrNotFound        = errors.New("resource not found")
	ErrConflict        = errors.New("resource already exists")
	ErrLimitReached    = errors.New("workspace limit reached")
	ErrUnavailable     = errors.New("service unavailable")
	ErrMFARequired     = errors.New("second factor required")
	ErrPasskeyRequired = errors.New("passkey verification required")
)
