package tests

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"
	"time"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/administration/commands"
	"fenlow/backend/internal/services/administration/queries"
)

func TestStaffSessionAndMFAIsolation(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	staffStore := repositories.NewStaffStore(store.Pool)
	key := []byte("01234567890123456789012345678901")
	secret := []byte("12345678901234567890")
	ciphertext, err := lib.Seal(key, secret)
	if err != nil {
		t.Fatal(err)
	}
	password, err := lib.HashPassword("a-long-password-123")
	if err != nil {
		t.Fatal(err)
	}
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{Email: "staff@example.test", DisplayName: "Staff User", PasswordHash: password})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Queries.VerifyUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if err := staffStore.Queries.CreateStaffAccount(ctx, admindbgen.CreateStaffAccountParams{
		UserID: user.ID, Role: "super_admin", SecretCiphertext: ciphertext, LastCounter: -1,
	}); err != nil {
		t.Fatal(err)
	}
	service := &administration.Service{Store: staffStore, Config: configs.StaffConfig{Key: key, SecurityEmail: "security@example.test"}, Emails: &emailRecorder{}}
	code := testMFACode(secret, time.Now().Unix()/30)
	token, principal, err := commands.Login(ctx, service, user.Email, "a-long-password-123", code)
	if err != nil || token == "" || !principal.Has("super_admins.create") {
		t.Fatalf("staff login failed: %v", err)
	}
	if _, _, err := commands.Login(ctx, service, user.Email, "a-long-password-123", code); !errors.Is(err, appErrors.ErrUnauthenticated) {
		t.Fatalf("replayed MFA accepted: %v", err)
	}
	if _, err := queries.StaffPrincipal(ctx, staffStore.Queries, token); err != nil {
		t.Fatal(err)
	}
	if err := commands.Logout(ctx, service, token); err != nil {
		t.Fatal(err)
	}
	if _, err := queries.StaffPrincipal(ctx, staffStore.Queries, token); !errors.Is(err, appErrors.ErrUnauthenticated) {
		t.Fatalf("revoked token accepted: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, "DELETE FROM staff_audit_events"); err == nil {
		t.Fatal("audit deletion allowed")
	}
}

func testMFACode(secret []byte, counter int64) string {
	var message [8]byte
	binary.BigEndian.PutUint64(message[:], uint64(counter))
	mac := hmac.New(sha1.New, secret)
	_, _ = mac.Write(message[:])
	digest := mac.Sum(nil)
	offset := digest[len(digest)-1] & 15
	value := binary.BigEndian.Uint32(digest[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}
