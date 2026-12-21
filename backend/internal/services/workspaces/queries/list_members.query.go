package queries

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
)

func ListMembers(ctx context.Context, store *repositories.Store, workspaceID, actorID uuid.UUID) ([]dbgen.ListMembersRow, error) {
	_, err := store.Queries.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, appErrors.ErrForbidden
	}
	if err != nil {
		return nil, err
	}
	return store.Queries.ListMembers(ctx, workspaceID)
}
