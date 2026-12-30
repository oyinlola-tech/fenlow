package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"
)

func TestWorkspaceMessagesAreScopedAndIdempotent(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "messages-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Message Studio")
	if err != nil {
		t.Fatal(err)
	}
	clientID := uuid.New()
	first, err := commands.SendMessage(ctx, store, ws.ID, user.ID, clientID, "Hello")
	if err != nil {
		t.Fatal(err)
	}
	retry, err := commands.SendMessage(ctx, store, ws.ID, user.ID, clientID, "Hello")
	if err != nil || retry.ID != first.ID {
		t.Fatalf("retry: %v %v", retry, err)
	}
	if _, err := commands.SendMessage(ctx, store, ws.ID, user.ID, clientID, "Changed"); !errors.Is(err, appErrors.ErrConflict) {
		t.Fatalf("conflicting retry: %v", err)
	}
	if _, err := commands.SendMessage(ctx, store, ws.ID, uuid.New(), uuid.New(), "Private"); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("nonmember send: %v", err)
	}
	if _, err := queries.ListMessages(ctx, store, ws.ID, uuid.New()); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("nonmember read: %v", err)
	}
	rows, err := queries.ListMessages(ctx, store, ws.ID, user.ID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("messages: %v %v", rows, err)
	}
}
