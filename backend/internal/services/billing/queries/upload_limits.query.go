package queries

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
)

func GetUploadLimits(ctx context.Context, store *repositories.Store, workspace, actor uuid.UUID) (billing.UploadLimits, error) {
	var limits billing.UploadLimits
	err := store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspace, UserID: actor})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && member.Role != "owner") {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		limits, err = billing.ReadUploadLimits(ctx, tx, workspace)
		return err
	})
	return limits, err
}
