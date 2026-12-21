package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"

	"github.com/google/uuid"
)

func TestMessageAttachmentsStayWithinWorkspace(t *testing.T) {
	store := testStore(t)
	store.MessageKey = []byte("01234567890123456789012345678901")
	ctx := context.Background()
	user, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "message-attachments@example.test", PasswordHash: "unused", DisplayName: "Owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	ws, err := createTrialWorkspace(ctx, store, user.ID, "Attachment Studio")
	if err != nil {
		t.Fatal(err)
	}
	otherUser, err := store.Queries.CreateUser(ctx, dbgen.CreateUserParams{
		Email: "other-attachments@example.test", PasswordHash: "unused", DisplayName: "Other",
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err := createTrialWorkspace(ctx, store, otherUser.ID, "Other Studio")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Queries.AddMember(ctx, dbgen.AddMemberParams{WorkspaceID: other.ID, UserID: user.ID, Role: "editor"}); err != nil {
		t.Fatal(err)
	}
	file := uuid.New()
	_, err = store.Pool.Exec(ctx, `INSERT INTO storage_reservations
		(id, workspace_id, actor_id, provider, bucket, object_key, size_bytes, checksum, status, expires_at)
		VALUES ($1,$2,$3,'r2','test-private',$4,100,$5,'completed',now())`,
		file, ws.ID, user.ID, file.String(), strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Pool.Exec(ctx, `INSERT INTO media_files(id, workspace_id, filename, content_type, size_bytes, created_by)
		VALUES ($1,$2,'photo.jpg','image/jpeg',100,$3)`, file, ws.ID, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := commands.SendMessageWithAttachments(ctx, store, other.ID, other.ID, user.ID, uuid.New(), "", nil, []uuid.UUID{file}); !errors.Is(err, appErrors.ErrInvalid) {
		t.Fatalf("cross-workspace attachment: %v", err)
	}
	client := uuid.New()
	message, err := commands.SendMessageWithAttachments(ctx, store, ws.ID, ws.ID, user.ID, client, "", nil, []uuid.UUID{file})
	if err != nil {
		t.Fatal(err)
	}
	retry, err := commands.SendMessageWithAttachments(ctx, store, ws.ID, ws.ID, user.ID, client, "", nil, []uuid.UUID{file})
	if err != nil || retry.ID != message.ID {
		t.Fatalf("retry: %v %v", retry, err)
	}
	views := []dtos.Message{dtos.MessageFrom(message)}
	if err := queries.AttachMessageDetails(ctx, store, ws.ID, ws.ID, views); err != nil {
		t.Fatal(err)
	}
	if len(views[0].Attachments) != 1 || views[0].Attachments[0].ID != file {
		t.Fatalf("attachments: %v", views[0].Attachments)
	}
}
