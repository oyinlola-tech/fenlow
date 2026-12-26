package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
)

func AcceptInvitation(ctx context.Context, store *repositories.Store, userID uuid.UUID, token string) error {
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		invitation, err := q.GetInvitationForUpdate(ctx, lib.TokenHash(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrInvalid
		}
		if err != nil {
			return err
		}
		user, err := q.GetUserByID(ctx, userID)
		if err != nil {
			return err
		}
		if !user.VerifiedAt.Valid || user.Email != invitation.Email {
			return appErrors.ErrForbidden
		}
		workspace, err := q.LockWorkspace(ctx, invitation.WorkspaceID)
		if err != nil {
			return err
		}
		if err := billing.CheckMembershipAccess(ctx, tx, workspace.ID, workspace.TrialEndsAt); err != nil {
			return err
		}
		count, err := q.CountMembers(ctx, workspace.ID)
		if err != nil {
			return err
		}
		if count >= constants.TrialMembers {
			return appErrors.ErrLimitReached
		}
		if _, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspace.ID, UserID: userID}); err == nil {
			return appErrors.ErrConflict
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := q.AddMember(ctx, dbgen.AddMemberParams{WorkspaceID: workspace.ID, UserID: userID, Role: invitation.Role}); err != nil {
			return err
		}
		if err := q.AcceptInvitation(ctx, invitation.ID); err != nil {
			return err
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspace.ID, ActorID: userID, Action: "member.joined"})
	})
}
