package signup

import (
	"testing"

	"fenlow/backend/internal/configs"
)

func TestEmailPolicy(t *testing.T) {
	policy := configs.SignupPolicy{DisposableDomains: map[string]struct{}{"temporary.example": {}}}
	for _, tc := range []struct {
		email string
		valid bool
	}{
		{"creator+studio@gmail.com", true},
		{"creator@uncommon.example", true},
		{"creator@temporary.example", false},
		{"not-an-email", false},
	} {
		if err := ValidateEmail(tc.email, policy); (err == nil) != tc.valid {
			t.Errorf("%s: %v", tc.email, err)
		}
	}
}
