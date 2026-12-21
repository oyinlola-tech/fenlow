package tests

import (
	"context"
	"errors"
	"testing"

	appErrors "fenlow/backend/internal/errors"
	auth "fenlow/backend/internal/services/auth/commands"
)

func TestVerificationTokensExpireAndAreSingleUse(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	emails := &emailRecorder{}
	service := &auth.Auth{Store: store, Emails: emails, WebURL: "https://example.test"}
	if err := service.Register(ctx, "expired@example.test", "Creator", "a-long-password-123"); err != nil {
		t.Fatal(err)
	}
	expired := emails.token(t)
	if _, err := store.Pool.Exec(ctx, "UPDATE verification_tokens SET expires_at=now()-interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	if err := service.Verify(ctx, expired); !errors.Is(err, appErrors.ErrInvalid) {
		t.Fatalf("expired token: %v", err)
	}
	if err := service.Register(ctx, "valid@example.test", "Creator", "a-long-password-123"); err != nil {
		t.Fatal(err)
	}
	token := emails.token(t)
	if err := service.Verify(ctx, token); err != nil {
		t.Fatal(err)
	}
	if err := service.Verify(ctx, token); !errors.Is(err, appErrors.ErrInvalid) {
		t.Fatalf("replayed token: %v", err)
	}
}
