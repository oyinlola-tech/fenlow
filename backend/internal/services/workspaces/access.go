package workspaces

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
)

func RequireMembership(ctx context.Context, q *dbgen.Queries, workspaceID, actorID uuid.UUID, manage bool) error {
	member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
	if errors.Is(err, pgx.ErrNoRows) {
		return appErrors.ErrForbidden
	}
	if err != nil {
		return err
	}
	if manage && !enums.Role(member.Role).CanManageLibrary() {
		return appErrors.ErrForbidden
	}
	return nil
}

func LockForManagement(ctx context.Context, q *dbgen.Queries, workspaceID, actorID uuid.UUID) error {
	if _, err := q.LockWorkspace(ctx, workspaceID); errors.Is(err, pgx.ErrNoRows) {
		return appErrors.ErrForbidden
	} else if err != nil {
		return err
	}
	return RequireMembership(ctx, q, workspaceID, actorID, true)
}
