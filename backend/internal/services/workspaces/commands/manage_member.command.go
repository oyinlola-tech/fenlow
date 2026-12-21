package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
)

func ManageMember(ctx context.Context, store *repositories.Store, workspaceID, actorID, targetID uuid.UUID, role *enums.Role) error {
	if role != nil && !role.Invitable() {
		return appErrors.ErrInvalid
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, _ pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		actor, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		if !enums.Role(actor.Role).CanInvite() {
			return appErrors.ErrForbidden
		}
		target, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: targetID})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		if err != nil {
			return err
		}
		if target.Role == string(enums.Owner) {
			return appErrors.ErrForbidden
		}
		if role == nil {
			err = q.RemoveMember(ctx, dbgen.RemoveMemberParams{WorkspaceID: workspaceID, UserID: targetID})
		} else {
			err = q.UpdateMemberRole(ctx, dbgen.UpdateMemberRoleParams{WorkspaceID: workspaceID, UserID: targetID, Role: string(*role)})
		}
		if err != nil {
			return err
		}
		action := "member.role_updated"
		if role == nil {
			action = "member.removed"
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: action})
	})
}
