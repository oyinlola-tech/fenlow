package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	media "fenlow/backend/internal/services/media/commands"
	storage "fenlow/backend/internal/services/storage/commands"
	"fenlow/backend/internal/storage/providers/s3"
	"fenlow/backend/internal/storage/routing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type archiveQueueRecorder struct {
	count int
}

func (q *archiveQueueRecorder) EnqueueArchive(_ context.Context, _ pgx.Tx, _, _ uuid.UUID) error {
	q.count++
	return nil
}

func TestArchiveMembershipAndDuplicates(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "archive-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := createTrialWorkspace(ctx, store, owner.ID, "Archive Studio")
	if err != nil {
		t.Fatal(err)
	}
	reservation, err := storage.ReserveStorage(ctx, store, workspace.ID, owner.ID,
		storage.Placement{Provider: enums.StorageR2, Bucket: "test-private"}, 100, strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, "UPDATE storage_reservations SET status='completed' WHERE id=$1", reservation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Pool.Exec(ctx, `INSERT INTO media_files(id,workspace_id,filename,content_type,size_bytes,created_by)
		VALUES($1,$2,'photo.jpg','image/jpeg',100,$3)`, reservation.ID, workspace.ID, owner.ID); err != nil {
		t.Fatal(err)
	}
	client, err := s3.New("https://storage.example.test", "auto", "test-private", "access", "secret")
	if err != nil {
		t.Fatal(err)
	}
	router, err := routing.New(enums.StorageR2, client, nil)
	if err != nil {
		t.Fatal(err)
	}
	queue := &archiveQueueRecorder{}
	if _, err := media.CreateArchive(ctx, store, router, queue, workspace.ID, uuid.New(), []uuid.UUID{reservation.ID}); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("nonmember archive: %v", err)
	}
	if _, err := media.CreateArchive(ctx, store, router, queue, workspace.ID, owner.ID, []uuid.UUID{reservation.ID, reservation.ID}); !errors.Is(err, appErrors.ErrInvalid) {
		t.Fatalf("duplicate archive file: %v", err)
	}
	if _, err := media.CreateArchive(ctx, store, router, queue, workspace.ID, owner.ID, []uuid.UUID{reservation.ID}); err != nil || queue.count != 1 {
		t.Fatalf("archive creation: %v, jobs: %d", err, queue.count)
	}
}
