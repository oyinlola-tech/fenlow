package signup

import (
	"context"
	"encoding/hex"
	"net"
	"time"

	"github.com/redis/go-redis/v9"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/requestmeta"
)

var failureScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then redis.call('EXPIRE', KEYS[1], ARGV[1]) end
if count >= tonumber(ARGV[2]) then
  redis.call('SET', KEYS[2], '1', 'EX', ARGV[3])
  redis.call('DEL', KEYS[1])
  return 1
end
return 0
`)

func signupKeys(remote string) (string, string) {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	key := hex.EncodeToString(lib.TokenHash(host))
	return "fenlow:signup:failures:" + key, "fenlow:signup:cooldown:" + key
}

func recordAbuse(ctx context.Context, outcome string) {
	if meta := requestmeta.From(ctx); meta != nil {
		meta.Abuse = outcome
	}
}

func (v *Verifier) CheckCooldown(ctx context.Context, remote string) error {
	if v.Cache == nil {
		recordAbuse(ctx, "unavailable")
		return appErrors.ErrUnavailable
	}
	_, cooldown := signupKeys(remote)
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

func (v *Verifier) ChallengeFailure(ctx context.Context, remote string) error {
	if v.Cache == nil {
		return appErrors.ErrUnavailable
	}
	failures, cooldown := signupKeys(remote)
	_, err := failureScript.Run(ctx, v.Cache, []string{failures, cooldown},
		int64(v.Policy.FailureWindow/time.Second), v.Policy.FailureLimit, int64(v.Policy.Cooldown/time.Second)).Result()
	return err
}
