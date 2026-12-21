package errors

import "errors"

var (
	Invalid         = errors.New("invalid request")
	Unauthenticated = errors.New("authentication required")
	Forbidden       = errors.New("access denied")
	NotFound        = errors.New("resource not found")
	Conflict        = errors.New("resource already exists")
	LimitReached    = errors.New("workspace limit reached")
	Unavailable     = errors.New("service unavailable")
	MFARequired     = errors.New("second factor required")
	PasskeyRequired = errors.New("passkey verification required")
)
