package commands

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/administration/queries"
)

type SupportView struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"workspaceId"`
	WorkspaceName string    `json:"workspaceName"`
	Members       int64     `json:"members"`
	TrialEndsAt   time.Time `json:"trialEndsAt"`
	ExpiresAt     time.Time `json:"expiresAt"`
}

func StartSupport(ctx context.Context, service *administration.Service, actor, workspace uuid.UUID, proof Proof) (SupportView, error) {
	var result SupportView
	err := service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if _, err := verifyStepUp(ctx, service, q, users, actor, constants.SupportAccess, proof); err != nil {
			return err
		}
		row, err := q.GetSupportWorkspace(ctx, workspace)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		if err != nil {
			return err
		}
		session, err := q.CreateSupportSession(ctx, admindbgen.CreateSupportSessionParams{
			OperatorID: actor, WorkspaceID: workspace, Reason: proof.Reason,
			ExpiresAt: time.Now().Add(constants.SupportSessionDuration),
		})
		if err != nil {
			return err
		}
		result = SupportView{ID: session.ID.String(), WorkspaceID: row.ID.String(), WorkspaceName: row.Name,
			Members: row.Members, TrialEndsAt: row.TrialEndsAt, ExpiresAt: session.ExpiresAt}
		return recordAction(ctx, service, q, tx, actor, "support.started", workspace.String(), proof.Reason)
	})
	return result, err
}

func ReadSupport(ctx context.Context, service *administration.Service, actor, sessionID uuid.UUID) (SupportView, error) {
	var result SupportView
	err := service.Store.Transaction(ctx, func(q *admindbgen.Queries, _ *dbgen.Queries, _ pgx.Tx) error {
		account, err := q.GetStaffByIDForUpdate(ctx, actor)
		if err != nil {
			return appErrors.ErrForbidden
		}
		principal, err := queries.AccountPrincipal(ctx, q, account.UserID, account.Role)
		if err != nil || !principal.Has(constants.SupportAccess) {
			return appErrors.ErrForbidden
		}
		session, err := q.GetSupportSessionForUpdate(ctx, admindbgen.GetSupportSessionForUpdateParams{ID: sessionID, OperatorID: actor})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		if err != nil {
			return err
		}
		row, err := q.GetSupportWorkspace(ctx, session.WorkspaceID)
		if err != nil {
			return err
		}
		result = SupportView{ID: session.ID.String(), WorkspaceID: row.ID.String(), WorkspaceName: row.Name,
			Members: row.Members, TrialEndsAt: row.TrialEndsAt, ExpiresAt: session.ExpiresAt}
		return q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
			ActorID: actor, Action: "support.viewed", Target: session.WorkspaceID.String(), Reason: session.Reason,
		})
	})
	return result, err
}

func EndSupport(ctx context.Context, service *administration.Service, actor, sessionID uuid.UUID) error {
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, _ *dbgen.Queries, _ pgx.Tx) error {
		session, err := q.GetSupportSessionForUpdate(ctx, admindbgen.GetSupportSessionForUpdateParams{ID: sessionID, OperatorID: actor})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := q.RevokeSupportSession(ctx, admindbgen.RevokeSupportSessionParams{ID: sessionID, OperatorID: actor}); err != nil {
			return err
		}
		return q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
			ActorID: actor, Action: "support.ended", Target: session.WorkspaceID.String(), Reason: session.Reason,
		})
	})
}
