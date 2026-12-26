package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/trials"
	"fenlow/backend/internal/validators"
)

func CreateWorkspace(ctx context.Context, store *repositories.Store, userID uuid.UUID, name string) (dbgen.Workspace, error) {
	name, err := validators.Name(name)
	if err != nil {
		return dbgen.Workspace{}, err
	}
	var workspace dbgen.Workspace
	err = store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		expiry, err := trials.WorkspaceExpiry(ctx, tx, userID)
		if err != nil {
			return err
		}
		workspace, err = q.CreateWorkspace(ctx, dbgen.CreateWorkspaceParams{
			Name: name, OwnerID: userID, TrialEndsAt: expiry,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return appErrors.ErrConflict
			}
			return err
		}
		if err := trials.BindWorkspace(ctx, tx, userID, workspace.ID); err != nil {
			return err
		}
		if err := q.AddMember(ctx, dbgen.AddMemberParams{WorkspaceID: workspace.ID, UserID: userID, Role: "owner"}); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspace.ID, ActorID: userID, Action: "workspace.created"})
	})
	return workspace, err
}
