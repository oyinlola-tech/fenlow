package tests

import (
	"context"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
)

func TestNativePushRegistrationOwnership(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	create := func(email string) dbgen.User {
		user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
			Email: email, PasswordHash: "unused", DisplayName: "Push user",
		})
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	owner := create("push-owner@example.test")
	other := create("push-other@example.test")
	token := "example-fcm-registration-token-123456789"
	if err := repositories.SaveNativePush(ctx, store, owner.ID, "android", token); err != nil {
		t.Fatal(err)
	}
	if err := repositories.DeleteNativePush(ctx, store, other.ID, token); err != nil {
		t.Fatal(err)
	}
	var ciphertext []byte
	if err := store.Pool.QueryRow(ctx, "SELECT token_ciphertext FROM native_push_registrations WHERE user_id=$1", owner.ID).Scan(&ciphertext); err != nil {
		t.Fatal(err)
	}
	plaintext, err := lib.Open(lib.CustomerAuthenticatorKey(store.MessageKey), ciphertext)
	if err != nil || string(plaintext) != token || string(ciphertext) == token {
		t.Fatal("invalid encrypted registration")
	}
	if err := repositories.DeleteNativePush(ctx, store, owner.ID, token); err != nil {
		t.Fatal(err)
	}
}
