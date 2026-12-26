package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	library "fenlow/backend/internal/services/library/commands"
	libraryQueries "fenlow/backend/internal/services/library/queries"
)

func TestLibraryAuthorizationAndLifecycle(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	owner, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "library-owner@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, owner.ID, "Library Studio")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.CreateContainer(ctx, store, ws.ID, uuid.New(), enums.Folder, "Private"); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("nonmember creation: %v", err)
	}
	folder, err := library.CreateContainer(ctx, store, ws.ID, owner.ID, enums.Folder, "Originals")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.CreateContainer(ctx, store, ws.ID, owner.ID, enums.Folder, "originals"); !errors.Is(err, appErrors.ErrConflict) {
		t.Fatalf("duplicate folder: %v", err)
	}
	if _, err := libraryQueries.ListContainers(ctx, store, ws.ID, uuid.New(), enums.Folder); !errors.Is(err, appErrors.ErrForbidden) {
		t.Fatalf("nonmember listing: %v", err)
	}
	if _, err := library.RenameContainer(ctx, store, ws.ID, owner.ID, folder.ID, enums.Collection, "Wrong kind"); !errors.Is(err, appErrors.ErrNotFound) {
		t.Fatalf("cross-kind rename: %v", err)
	}
	if _, err := library.RenameContainer(ctx, store, ws.ID, owner.ID, folder.ID, enums.Folder, "Edited"); err != nil {
		t.Fatal(err)
	}
	rows, err := libraryQueries.ListContainers(ctx, store, ws.ID, owner.ID, enums.Folder)
	if err != nil || len(rows) != 1 || rows[0].Name != "Edited" {
		t.Fatalf("listing: %v %v", rows, err)
	}
	if err := library.DeleteContainer(ctx, store, ws.ID, owner.ID, folder.ID, enums.Folder); err != nil {
		t.Fatal(err)
	}
}
