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

func TestRepliesStayWithinConversationAndAreIdempotent(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "message-replies@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Reply Studio")
	if err != nil {
		t.Fatal(err)
	}
	parent, err := commands.SendMessage(ctx, store, ws.ID, user.ID, uuid.New(), "Original")
	if err != nil {
		t.Fatal(err)
	}
	client := uuid.New()
	reply, err := commands.SendConversationMessage(ctx, store, ws.ID, ws.ID, user.ID, client, "Reply", parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := commands.SendConversationMessage(ctx, store, ws.ID, ws.ID, user.ID, client, "Reply", parent.ID)
	if err != nil || retry.ID != reply.ID {
		t.Fatalf("retry: %v %v", retry, err)
	}
	if _, err := commands.SendConversationMessage(ctx, store, ws.ID, ws.ID, user.ID, client, "Reply"); !errors.Is(err, appErrors.ErrConflict) {
		t.Fatalf("changed reply target: %v", err)
	}
	if _, err := commands.SendConversationMessage(ctx, store, ws.ID, ws.ID, user.ID, uuid.New(), "Invalid", uuid.New()); !errors.Is(err, appErrors.ErrInvalid) {
		t.Fatalf("unknown reply target: %v", err)
	}
	rows, err := queries.ListMessages(ctx, store, ws.ID, user.ID)
	if err != nil || len(rows) != 2 {
		t.Fatalf("history after rejected reply: %v %v", rows, err)
	}
}
