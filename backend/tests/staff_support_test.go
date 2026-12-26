package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/administration/commands"
)

func TestSupportAccessExpiresAndIsRevoked(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	staffStore := repositories.NewStaffStore(store.Pool)
	key := []byte("01234567890123456789012345678901")
	secret := []byte("12345678901234567890")
	encrypted, err := lib.Seal(key, secret)
	if err != nil {
		t.Fatal(err)
	}
	password, err := lib.HashPassword("a-long-password-123")
	if err != nil {
		t.Fatal(err)
	}
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "support@example.test", DisplayName: "Support User", PasswordHash: password,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Queries.VerifyUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if err := staffStore.Queries.CreateStaffAccount(ctx, admindbgen.CreateStaffAccountParams{
		UserID: user.ID, Role: "support_agent", SecretCiphertext: encrypted, LastCounter: -1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := staffStore.Queries.AssignStaffPermission(ctx, admindbgen.AssignStaffPermissionParams{
		UserID: user.ID, Permission: "support.access_customer_view",
	}); err != nil {
		t.Fatal(err)
	}
	for _, permission := range []string{"support.read", "support.respond"} {
		if err := staffStore.Queries.AssignStaffPermission(ctx, admindbgen.AssignStaffPermissionParams{
			UserID: user.ID, Permission: permission,
		}); err != nil {
			t.Fatal(err)
		}
	}
	space, err := createTrialWorkspace(ctx, store, user.ID, "Support workspace")
	if err != nil {
		t.Fatal(err)
	}
	service := &administration.Service{Store: staffStore, Config: configs.StaffConfig{Key: key}, Emails: &emailRecorder{}}
	view, err := commands.StartSupport(ctx, service, user.ID, space.ID, commands.Proof{
		Password: "a-long-password-123", Code: testMFACode(secret, time.Now().Unix()/30),
		Reason: "Investigate workspace settings", Confirmation: "CONFIRM",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessionID, err := uuid.Parse(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := commands.AddSupportNote(ctx, service, user.ID, sessionID, "Workspace access reviewed"); err != nil {
		t.Fatal(err)
	}
	notes, err := commands.ReadSupportNotes(ctx, service, user.ID, sessionID)
	if err != nil || len(notes) != 1 {
		t.Fatalf("support notes: %v", err)
	}
	if _, err := commands.ReadSupport(ctx, service, user.ID, sessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := commands.ReadSupport(ctx, service, uuid.New(), sessionID); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("unexpected cross-operator access: %v", err)
	}
	if err := commands.EndSupport(ctx, service, user.ID, sessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := commands.ReadSupport(ctx, service, user.ID, sessionID); !errors.Is(err, appErrors.ErrNotFound) {
		t.Fatalf("revoked support access accepted: %v", err)
	}
}
