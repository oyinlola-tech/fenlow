package commands

import (
	"context"

	"github.com/google/uuid"

	"fenlow/backend/internal/repositories"
	storage "fenlow/backend/internal/services/storage/commands"
)

func AbortUpload(ctx context.Context, store *repositories.Store, workspace, actor, id uuid.UUID) error {
	return storage.AbortStorage(ctx, store, workspace, actor, id)
}
