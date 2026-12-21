package tests

import (
	"context"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"

	"github.com/google/uuid"
)

func TestWorkspaceMessageNotificationsExcludeSender(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "message-notification@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Notification Studio")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := commands.SendMessage(ctx, store, ws.ID, user.ID, uuid.New(), "Private body"); err != nil {
		t.Fatal(err)
	}
	items, err := queries.NotificationInbox(ctx, store, ws.ID, user.ID, nil)
	if err != nil || len(items) != 0 {
		t.Fatalf("sender inbox: %v %v", items, err)
	}
	if _, err := queries.NotificationInbox(ctx, store, ws.ID, uuid.New(), nil); err == nil {
		t.Fatal("nonmember accessed inbox")
	}
	if err := commands.SetConversationMuted(ctx, store, ws.ID, ws.ID, user.ID, true); err != nil {
		t.Fatal(err)
	}
	muted, err := queries.ConversationMuted(ctx, store, ws.ID, ws.ID, user.ID)
	if err != nil || !muted {
		t.Fatalf("mute preference: %v %v", muted, err)
	}
}
