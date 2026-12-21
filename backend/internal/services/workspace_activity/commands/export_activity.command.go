package commands

import (
	"context"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
	appErrors "fenlow/backend/internal/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func RecordExport(ctx context.Context, store *repositories.Store, workspace, actor uuid.UUID) error {
	return store.Transaction(ctx, func(q *dbgen.Queries, _ pgx.Tx) error {
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspace, UserID: actor})
		if err != nil || (member.Role != "owner" && member.Role != "administrator") { return appErrors.Forbidden }
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspace, ActorID: actor, Action: "activity.export_requested"})
	})
}
