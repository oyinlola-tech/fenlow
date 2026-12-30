package tests

import (
	"context"
	"errors"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/uploads/queries"

	"github.com/google/uuid"
)

func TestMediaPagination(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "media-pages@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, owner.ID, "Pagination Studio")
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Pool.Exec(ctx, `WITH reservations AS (
		INSERT INTO storage_reservations
		(id, workspace_id, actor_id, provider, bucket, object_key, size_bytes, checksum, status, expires_at)
		SELECT md5($1::uuid::text || n::text)::uuid, $1, $2, 'r2', 'test-private',
		'pages/' || n, 1, repeat('a', 64), 'completed', now()
		FROM generate_series(1, 101) AS n RETURNING id
	)
	INSERT INTO media_files(id, workspace_id, filename, content_type, size_bytes, created_by)
	SELECT id, $1, id::text, 'image/jpeg', 1, $2 FROM reservations`, ws.ID, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	first, err := queries.ListMedia(ctx, store, ws.ID, owner.ID, uuid.Nil)
	if err != nil || len(first) != 100 {
		t.Fatalf("first page: %d, %v", len(first), err)
	}
	second, err := queries.ListMedia(ctx, store, ws.ID, owner.ID, first[99].ID)
	if err != nil || len(second) != 1 {
		t.Fatalf("second page: %d, %v", len(second), err)
	}
	for _, file := range first {
		if file.ID == second[0].ID {
			t.Fatal("duplicate media across pages")
		}
	}
	if _, err := queries.ListMedia(ctx, store, ws.ID, owner.ID, uuid.New()); !errors.Is(err, appErrors.ErrNotFound) {
		t.Fatalf("unknown cursor: %v", err)
	}
	if _, err := queries.ListMedia(ctx, store, ws.ID, uuid.New(), first[99].ID); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("unauthorized cursor: %v", err)
	}
}
