package signup

import (
	"context"
	"strings"
	"time"

	appErrors "fenlow/backend/internal/errors"
)

func verificationKeys(remote string) (string, string) {
	failures, cooldown := signupKeys(remote)
	return strings.Replace(failures, "fenlow:signup:", "fenlow:verification:", 1),
		strings.Replace(cooldown, "fenlow:signup:", "fenlow:verification:", 1)
}

func (v *Verifier) CheckVerificationCooldown(ctx context.Context, remote string) error {
	if v.Cache == nil {
		return appErrors.Unavailable
	}
	_, cooldown := verificationKeys(remote)
	count, err := v.Cache.Exists(ctx, cooldown).Result()
	if err != nil {
		return appErrors.Unavailable
	}
	if count > 0 {
		return appErrors.LimitReached
	}
	return nil
}

func (v *Verifier) VerificationFailure(ctx context.Context, remote string) error {
	if v.Cache == nil {
		return appErrors.Unavailable
	}
	failures, cooldown := verificationKeys(remote)
	_, err := failureScript.Run(ctx, v.Cache, []string{failures, cooldown},
		int64(v.Policy.FailureWindow/time.Second), v.Policy.VerificationFailureLimit,
		int64(v.Policy.Cooldown/time.Second)).Result()
	if err != nil {
		return appErrors.Unavailable
	}
	return nil
}

func (v *Verifier) VerificationSuccess(ctx context.Context, remote string) {
	if v.Cache == nil {
		return
	}
	failures, cooldown := verificationKeys(remote)
	_ = v.Cache.Del(ctx, failures, cooldown).Err()
}
