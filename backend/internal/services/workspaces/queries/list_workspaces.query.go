package queries

import (
	"context"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
	"github.com/google/uuid"
)

func ListWorkspaces(ctx context.Context, store *repositories.Store, userID uuid.UUID) ([]dbgen.ListUserWorkspacesRow, error) {
	return store.Queries.ListUserWorkspaces(ctx, userID)
}
