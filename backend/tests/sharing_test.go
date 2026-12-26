package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	sharing "fenlow/backend/internal/services/sharing/commands"
	"fenlow/backend/internal/services/sharing/queries"
)

func TestSharesRejectUnrelatedFiles(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "share-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, owner.ID, "Share Studio")
	if err != nil {
		t.Fatal(err)
	}
	_, err = sharing.CreateShare(ctx, store, ws.ID, owner.ID, sharing.ShareInput{
		FileIDs: []uuid.UUID{uuid.New()}, ExpiresAt: time.Now().Add(time.Hour),
	})
	if !errors.Is(err, appErrors.ErrNotFound) {
		t.Fatalf("unrelated file accepted: %v", err)
	}
	if _, err := queries.SharedFiles(ctx, store, "invalid", ""); !errors.Is(err, appErrors.ErrNotFound) {
		t.Fatalf("invalid token accepted: %v", err)
	}
}
