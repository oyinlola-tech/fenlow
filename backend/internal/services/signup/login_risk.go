package signup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"time"

	appErrors "fenlow/backend/internal/errors"
)

func loginRiskKeys(remote string) (string, string) {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	sum := sha256.Sum256([]byte(host))
	key := hex.EncodeToString(sum[:])
	return "fenlow:login:failures:" + key, "fenlow:login:challenge:" + key
}

func (v *Verifier) LoginChallengeRequired(ctx context.Context, remote string) (bool, error) {
	if v.Cache == nil {
		return false, appErrors.ErrUnavailable
	}
	_, challenge := loginRiskKeys(remote)
	count, err := v.Cache.Exists(ctx, challenge).Result()
	if err != nil {
		return false, appErrors.ErrUnavailable
	}
	return count > 0, nil
}

func (v *Verifier) LoginFailure(ctx context.Context, remote string) error {
	recordAbuse(ctx, "invalid_credentials")
	if v.Cache == nil {
		return appErrors.ErrUnavailable
	}
	failures, challenge := loginRiskKeys(remote)
	triggered, err := failureScript.Run(ctx, v.Cache, []string{failures, challenge},
		int64(v.Policy.FailureWindow/time.Second), v.Policy.LoginFailureLimit, int64(v.Policy.Cooldown/time.Second)).Int64()
	if err != nil {
		recordAbuse(ctx, "unavailable")
	} else if triggered != 0 {
		recordAbuse(ctx, "threshold_triggered")
	}
	return err
}

func (v *Verifier) LoginSuccess(ctx context.Context, remote string) {
	recordAbuse(ctx, "passed")
	if v.Cache == nil {
		return
	}
	failures, challenge := loginRiskKeys(remote)
	_ = v.Cache.Del(ctx, failures, challenge).Err()
}
