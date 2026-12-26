package tests

import (
	"context"
	"errors"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"

	"github.com/google/uuid"
)

func TestMessageMutationsRequireOwnershipAndPreserveHistory(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "message-mutations@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Mutation Studio")
	if err != nil {
		t.Fatal(err)
	}
	message, err := commands.SendMessage(ctx, store, ws.ID, user.ID, uuid.New(), "Original")
	if err != nil {
		t.Fatal(err)
	}
	if err := commands.MutateMessage(ctx, store, ws.ID, ws.ID, uuid.New(), message.ID, "Unauthorized", false); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("unauthorized edit: %v", err)
	}
	if err := commands.MutateMessage(ctx, store, ws.ID, ws.ID, user.ID, message.ID, "Edited", false); err != nil {
		t.Fatal(err)
	}
	edited, err := queries.ConversationMessage(ctx, store, ws.ID, ws.ID, user.ID, message.ID)
	if err != nil || edited.Body != "Edited" || edited.Sequence != message.Sequence {
		t.Fatalf("edited message: %v %v", edited, err)
	}
	if err := commands.MutateMessage(ctx, store, ws.ID, ws.ID, user.ID, message.ID, "", true); err != nil {
		t.Fatal(err)
	}
	deleted, err := queries.ConversationMessage(ctx, store, ws.ID, ws.ID, user.ID, message.ID)
	if err != nil || deleted.Body != "" || deleted.Sequence != message.Sequence {
		t.Fatalf("deleted message: %v %v", deleted, err)
	}
	if err := commands.MutateMessage(ctx, store, ws.ID, ws.ID, user.ID, message.ID, "Restore", false); !errors.Is(err, appErrors.ErrNotFound) {
		t.Fatalf("edited deleted message: %v", err)
	}
}
