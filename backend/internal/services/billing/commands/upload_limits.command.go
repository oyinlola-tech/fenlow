package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/billingdbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
)

func SetUploadLimits(ctx context.Context, store *repositories.Store, workspace, actor uuid.UUID, session string, limits billing.UploadLimits) error {
	if err := billing.ValidateUploadLimits(limits); err != nil {
		return err
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspace); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspace, UserID: actor})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && member.Role != "owner") {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		if err := billing.RequireSensitiveSession(ctx, tx, actor, session); err != nil {
			return err
		}
		if err := billingdbgen.New(tx).SetWorkspaceUploadLimits(ctx, billingdbgen.SetWorkspaceUploadLimitsParams{
			WorkspaceID: workspace, MonthlyMaxFiles: billing.NullableLimit(limits.MonthlyMaxFiles),
			MonthlyMaxBytes: billing.NullableLimit(limits.MonthlyMaxBytes),
		}); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspace, ActorID: actor, Action: "billing.upload_limits_updated"})
	})
}
