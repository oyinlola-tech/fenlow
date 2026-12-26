package tests

import (
	"context"
	"errors"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"

	"github.com/google/uuid"
)

func TestMessageReactionsAreScopedAndIdempotent(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "message-reactions@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Reaction Studio")
	if err != nil {
		t.Fatal(err)
	}
	message, err := commands.SendMessage(ctx, store, ws.ID, user.ID, uuid.New(), "Hello")
	if err != nil {
		t.Fatal(err)
	}
	if err := commands.SetMessageReaction(ctx, store, ws.ID, ws.ID, uuid.New(), message.ID, "like", true); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("unauthorized reaction: %v", err)
	}
	if err := commands.SetMessageReaction(ctx, store, ws.ID, ws.ID, user.ID, message.ID, "invalid", true); !errors.Is(err, appErrors.ErrInvalid) {
		t.Fatalf("invalid reaction: %v", err)
	}
	for range 2 {
		if err := commands.SetMessageReaction(ctx, store, ws.ID, ws.ID, user.ID, message.ID, "like", true); err != nil {
			t.Fatal(err)
		}
	}
	views := []dtos.Message{dtos.MessageFrom(message)}
	if err := queries.AttachMessageDetails(ctx, store, ws.ID, ws.ID, views); err != nil {
		t.Fatal(err)
	}
	if len(views[0].Reactions) != 1 || views[0].Reactions[0].UserID != user.ID {
		t.Fatalf("unexpected reactions: %v", views[0].Reactions)
	}
	if err := commands.SetMessageReaction(ctx, store, ws.ID, ws.ID, user.ID, message.ID, "like", false); err != nil {
		t.Fatal(err)
	}
	if err := queries.AttachMessageDetails(ctx, store, ws.ID, ws.ID, views); err != nil {
		t.Fatal(err)
	}
	if len(views[0].Reactions) != 0 {
		t.Fatalf("reaction was not removed: %v", views[0].Reactions)
	}
	rows, err := queries.ListMessages(ctx, store, ws.ID, user.ID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("history: %v %v", rows, err)
	}
}
