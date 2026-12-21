package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/validators"
)

func InviteMember(ctx context.Context, store *repositories.Store, emails jobs.EmailSender, webURL string,
	workspaceID, actorID uuid.UUID, email string, role enums.Role) error {
	email, err := validators.Email(email)
	if err != nil || !role.Invitable() {
		return appErrors.ErrInvalid
	}
	token, hash, err := lib.NewToken()
	if err != nil {
		return err
	}
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		workspace, err := q.LockWorkspace(ctx, workspaceID)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		}
		if err != nil {
			return err
		}
		if !enums.Role(member.Role).CanInvite() {
			return appErrors.ErrForbidden
		}
		if err := billing.CheckMembershipAccess(ctx, tx, workspace.ID, workspace.TrialEndsAt); err != nil {
			return err
		}
		count, err := q.CountMembers(ctx, workspaceID)
		if err != nil {
			return err
		}
		if count >= constants.TrialMembers {
			return appErrors.ErrLimitReached
		}
		_, err = q.CreateInvitation(ctx, dbgen.CreateInvitationParams{WorkspaceID: workspaceID,
			Email: email, Role: string(role), TokenHash: hash, ExpiresAt: time.Now().Add(constants.InvitationDuration)})
		if err != nil {
			return err
		}
		if err := q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "member.invited"}); err != nil {
			return err
		}
		return emails.Enqueue(ctx, tx, jobs.EmailMessage{To: email, Subject: "Fenlow workspace invitation",
			Body: fmt.Sprintf("You were invited to %s. Sign in and accept: %s/accept-invitation?token=%s", workspace.Name, webURL, token)})
	})
}
