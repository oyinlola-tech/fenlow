package constants

import "time"

const (
	TrialDuration              = 30 * 24 * time.Hour
	TrialBytes           int64 = 2_000_000_000
	TrialMembers         int64 = 5
	SessionDuration            = 7 * 24 * time.Hour
	VerificationDuration       = 24 * time.Hour
	InvitationDuration         = 7 * 24 * time.Hour
)
