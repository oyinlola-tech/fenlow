package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
)

func TestEncryptedHistoryRecipientIsolation(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "history-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "history-other@example.test", PasswordHash: "unused", DisplayName: "Other",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, owner.ID, "History Studio")
	if err != nil {
		t.Fatal(err)
	}
	device := uuid.New()
	_, err = store.Pool.Exec(ctx, `INSERT INTO messaging_devices(id,user_id,credential,credential_hash,approved_at,approved_by)
		VALUES ($1,$2,$3,$4,now(),$1)`, device, owner.ID, []byte("credential"), []byte("hash"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Pool.Exec(ctx, "INSERT INTO messaging_encryption_groups(conversation_id,group_id,epoch) VALUES ($1,$2,0)", ws.ID, []byte("group"))
	if err != nil {
		t.Fatal(err)
	}
	input := repositories.EncryptedEventInput{
		Conversation: ws.ID, Actor: owner.ID, Device: device, ClientID: uuid.New(),
		Epoch: 0, Kind: "commit", Payload: []byte("opaque"), Recipients: []uuid.UUID{device},
	}
	invalid := input
	invalid.Recipients = []uuid.UUID{uuid.New()}
	if _, err := repositories.AppendEncryptedEvent(ctx, store, invalid); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatal("invalid recipient accepted", err)
	}
	id, err := repositories.AppendEncryptedEvent(ctx, store, input)
	if err != nil {
		t.Fatal(err)
	}
	retried, err := repositories.AppendEncryptedEvent(ctx, store, input)
	if err != nil || retried != id {
		t.Fatal("retry did not return original event", err)
	}
	changed := input
	changed.Payload = []byte("different")
	if _, err := repositories.AppendEncryptedEvent(ctx, store, changed); !errors.Is(err, appErrors.ErrConflict) {
		t.Fatal("conflicting retry accepted", err)
	}
	rows, err := repositories.EncryptedHistory(ctx, store, ws.ID, owner.ID, device, 0)
	if err != nil || len(rows) != 1 || string(rows[0].Payload) != "opaque" {
		t.Fatal("authorized history unavailable", err)
	}
	rows, err = repositories.EncryptedHistory(ctx, store, ws.ID, other.ID, device, 0)
	if err != nil || len(rows) != 0 {
		t.Fatal("cross-account history exposed", err)
	}
	_, err = store.Pool.Exec(ctx, "UPDATE messaging_devices SET revoked_at=now() WHERE id=$1", device)
	if err != nil {
		t.Fatal(err)
	}
	rows, err = repositories.EncryptedHistory(ctx, store, ws.ID, owner.ID, device, 0)
	if err != nil || len(rows) != 0 {
		t.Fatal("revoked device history exposed", err)
	}
}
