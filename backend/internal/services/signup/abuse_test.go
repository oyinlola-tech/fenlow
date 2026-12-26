package signup

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"fenlow/backend/internal/requestmeta"

	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/configs"
	appErrors "fenlow/backend/internal/errors"
)

func TestTemporaryChallengeCooldown(t *testing.T) {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		t.Skip("REDIS_URL is required")
	}
	options, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal(err)
	}
	cache := redis.NewClient(options)
	defer func() { _ = cache.Close() }()
	ctx := context.Background()
	remote := "192.0.2.243:4000"
	failures, cooldown := signupKeys(remote)
	otherFailures, otherCooldown := signupKeys("192.0.2.244:4000")
	loginFailures, loginChallenge := loginRiskKeys(remote)
	verificationFailures, verificationCooldown := verificationKeys(remote)
	defer cache.Del(ctx, failures, cooldown, otherFailures, otherCooldown, loginFailures, loginChallenge, verificationFailures, verificationCooldown)
	v := Verifier{Cache: cache, Policy: configs.SignupPolicy{FailureLimit: 2, FailureWindow: time.Minute, Cooldown: time.Minute}}
	if err := v.ChallengeFailure(ctx, remote); err != nil {
		t.Fatal(err)
	}
	if err := v.CheckCooldown(ctx, remote); err != nil {
		t.Fatal(err)
	}
	if err := v.ChallengeFailure(ctx, remote); err != nil {
		t.Fatal(err)
	}
	if err := v.CheckCooldown(ctx, "192.0.2.243:5000"); !errors.Is(err, appErrors.ErrLimitReached) {
		t.Fatalf("expected cooldown: %v", err)
	}
	if err := v.CheckCooldown(ctx, "192.0.2.244:4000"); err != nil {
		t.Fatal(err)
	}
}

func TestAbuseOutcomeUsesRequestContext(t *testing.T) {
	meta := &requestmeta.Request{}
	ctx := requestmeta.With(context.Background(), meta)
	recordAbuse(ctx, "cooldown")
	if meta.Abuse != "cooldown" {
		t.Fatal("abuse outcome missing")
	}
}
