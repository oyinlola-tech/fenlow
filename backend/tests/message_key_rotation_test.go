package tests

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"
	"fenlow/backend/internal/workers"
)

func TestMessageRotationPreservesHistory(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "rotation-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Rotation Studio")
	if err != nil {
		t.Fatal(err)
	}
	message, err := commands.SendMessage(ctx, store, ws.ID, user.ID, uuid.New(), "Private history")
	if err != nil {
		t.Fatal(err)
	}
	config, err := json.Marshal(map[string]string{"next": base64.StdEncoding.EncodeToString([]byte("abcdefghijklmnopqrstuvwxyz123456"))})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FENLOW_MESSAGE_KEYS", string(config))
	t.Setenv("FENLOW_MESSAGE_ACTIVE_KEY", "next")
	store.MessageKeys, err = lib.LoadMessageKeys(store.MessageKey)
	if err != nil {
		t.Fatal(err)
	}
	count, err := workers.RotateMessageKeysBatch(ctx, store)
	if err != nil || count != 1 {
		t.Fatalf("rotation: %d %v", count, err)
	}
	count, err = workers.RotateMessageKeysBatch(ctx, store)
	if err != nil || count != 0 {
		t.Fatalf("repeat: %d %v", count, err)
	}
	var body string
	if err := store.Pool.QueryRow(ctx, "SELECT body FROM workspace_messages WHERE id=$1", message.ID).Scan(&body); err != nil || !strings.HasPrefix(body, "v1.next.") {
		t.Fatal("message was not rotated", err)
	}
	rows, err := queries.ListMessages(ctx, store, ws.ID, user.ID)
	if err != nil || len(rows) != 1 || rows[0].Body != "Private history" {
		t.Fatal("history was not preserved", err)
	}
}
