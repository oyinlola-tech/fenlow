package queries

import (
	"context"

	"github.com/google/uuid"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
)

func ListWorkspaces(ctx context.Context, store *repositories.Store, userID uuid.UUID) ([]dbgen.ListUserWorkspacesRow, error) {
	return store.Queries.ListUserWorkspaces(ctx, userID)
}
