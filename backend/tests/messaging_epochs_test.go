package tests

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
)

func TestMessagingEpochConcurrentAdvance(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "epoch-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Epoch Studio")
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Pool.Exec(ctx, "INSERT INTO messaging_encryption_groups(conversation_id,group_id,epoch) VALUES ($1,$2,0)", ws.ID, []byte("group"))
	if err != nil {
		t.Fatal(err)
	}
	device := uuid.New()
	_, err = store.Pool.Exec(ctx, `INSERT INTO messaging_devices(id,user_id,credential,credential_hash,approved_at,approved_by)
		VALUES ($1,$2,$3,$4,now(),$1)`, device, user.ID, []byte("credential"), []byte("hash"))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repositories.AppendEncryptedEvent(ctx, store, repositories.EncryptedEventInput{
				Conversation: ws.ID, Actor: user.ID, Device: device, ClientID: uuid.New(),
				Epoch: 0, Kind: "commit", Payload: []byte("opaque commit"), Recipients: []uuid.UUID{device},
			})
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, appErrors.ErrConflict) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatalf("advanced %d times", success)
	}
	var epoch, count int64
	if err := store.Pool.QueryRow(ctx, "SELECT epoch FROM messaging_encryption_groups WHERE conversation_id=$1", ws.ID).Scan(&epoch); err != nil {
		t.Fatal(err)
	}
	if err := store.Pool.QueryRow(ctx, "SELECT count(*) FROM messaging_encrypted_events WHERE conversation_id=$1", ws.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if epoch != 1 || count != 1 {
		t.Fatalf("epoch %d events %d", epoch, count)
	}
}
