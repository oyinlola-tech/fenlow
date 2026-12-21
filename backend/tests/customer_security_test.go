package tests

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	appErrors "fenlow/backend/internal/errors"
	auth "fenlow/backend/internal/services/auth/commands"
)

func customerCode(secret []byte, now time.Time) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(now.Unix()/30))
	mac := hmac.New(sha1.New, secret)
	_, _ = mac.Write(counter[:])
	digest := mac.Sum(nil)
	offset := digest[len(digest)-1] & 15
	value := binary.BigEndian.Uint32(digest[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

func TestCustomerAuthenticatorRequiresFreshCode(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	store.MessageKey = make([]byte, 32)
	service := &auth.Auth{Store: store, Emails: &emailRecorder{}, WebURL: "https://example.test"}
	if err := service.Register(ctx, "security@example.test", "Security User", "long-password-123"); err != nil {
		t.Fatal(err)
	}
	user, err := store.Queries.GetUserByEmail(ctx, "security@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE users SET verified_at=now() WHERE id=$1", user.ID); err != nil {
		t.Fatal(err)
	}
	uri, err := service.BeginCustomerMFA(ctx, user.ID, "long-password-123")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(uri)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(parsed.Query().Get("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ConfirmCustomerMFA(ctx, user.ID, customerCode(secret, time.Now().Add(-30*time.Second))); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Login(ctx, user.Email, "long-password-123"); !errors.Is(err, appErrors.ErrMFARequired) {
		t.Fatalf("expected MFA challenge, got %v", err)
	}
	code := customerCode(secret, time.Now())
	if _, err := service.Login(ctx, user.Email, "long-password-123", code); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Login(ctx, user.Email, "long-password-123", code); err == nil {
		t.Fatal("replayed code accepted")
	}
}
