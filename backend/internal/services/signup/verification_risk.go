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
		recordAbuse(ctx, "unavailable")
		return appErrors.ErrUnavailable
	}
	_, cooldown := verificationKeys(remote)
	count, err := v.Cache.Exists(ctx, cooldown).Result()
	if err != nil {
		recordAbuse(ctx, "unavailable")
		return appErrors.ErrUnavailable
	}
	if count > 0 {
		recordAbuse(ctx, "cooldown")
		return appErrors.ErrLimitReached
	}
	recordAbuse(ctx, "passed")
	return nil
}

func (v *Verifier) VerificationFailure(ctx context.Context, remote string) error {
	if v.Cache == nil {
		return appErrors.ErrUnavailable
	}
	failures, cooldown := verificationKeys(remote)
	_, err := failureScript.Run(ctx, v.Cache, []string{failures, cooldown},
		int64(v.Policy.FailureWindow/time.Second), v.Policy.VerificationFailureLimit,
		int64(v.Policy.Cooldown/time.Second)).Result()
	if err != nil {
		return appErrors.ErrUnavailable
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
