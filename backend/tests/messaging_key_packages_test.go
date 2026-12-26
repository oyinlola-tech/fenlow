package tests

import (
	"context"
	"errors"
	"sync"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
)

func TestMessagingKeyPackageClaimOnce(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "key-package@example.test", PasswordHash: "unused", DisplayName: "Device owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	var device string
	err = store.Pool.QueryRow(ctx, `INSERT INTO messaging_devices(user_id,credential,credential_hash)
		VALUES ($1,$2,$3) RETURNING id::text`, user.ID, []byte("credential"), []byte("hash")).Scan(&device)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Pool.Exec(ctx, `INSERT INTO messaging_key_packages(device_id,package_hash,package,expires_at)
		VALUES ($1,$2,$3,now()+interval '1 hour')`, device, []byte("package-hash"), []byte("package"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositories.ClaimMessagingKeyPackage(ctx, store, user.ID); !errors.Is(err, appErrors.ErrNotFound) {
		t.Fatal("unapproved device was available", err)
	}
	_, err = store.Pool.Exec(ctx, "UPDATE messaging_devices SET approved_at=now(),approved_by=id WHERE id=$1", device)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repositories.ClaimMessagingKeyPackage(ctx, store, user.ID)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, appErrors.ErrNotFound) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatalf("claimed %d times", success)
	}
}
