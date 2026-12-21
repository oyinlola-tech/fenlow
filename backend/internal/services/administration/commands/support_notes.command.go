package commands

import (
	"context"
	"errors"
	"strings"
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

type SupportNote struct {
	ID         string    `json:"id"`
	OperatorID string    `json:"operatorId"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"createdAt"`
}

func supportWorkspace(ctx context.Context, q *admindbgen.Queries, actor, sessionID uuid.UUID, permission string) (admindbgen.StaffSupportSession, error) {
	account, err := q.GetStaffByIDForUpdate(ctx, actor)
	if errors.Is(err, pgx.ErrNoRows) {
		return admindbgen.StaffSupportSession{}, appErrors.ErrForbidden
	}
	if err != nil {
		return admindbgen.StaffSupportSession{}, err
	}
	principal, err := queries.AccountPrincipal(ctx, q, account.UserID, account.Role)
	if err != nil {
		return admindbgen.StaffSupportSession{}, err
	}
	if !principal.Has(constants.SupportAccess) || !principal.Has(permission) {
		return admindbgen.StaffSupportSession{}, appErrors.ErrForbidden
	}
	session, err := q.GetSupportSessionForUpdate(ctx, admindbgen.GetSupportSessionForUpdateParams{ID: sessionID, OperatorID: actor})
	if errors.Is(err, pgx.ErrNoRows) {
		return session, appErrors.ErrNotFound
	}
	return session, err
}

func AddSupportNote(ctx context.Context, service *administration.Service, actor, sessionID uuid.UUID, body string) error {
	body = strings.TrimSpace(body)
	if len([]rune(body)) == 0 || len([]rune(body)) > constants.SupportNoteMaxLength {
		return appErrors.ErrInvalid
	}
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, _ *dbgen.Queries, _ pgx.Tx) error {
		session, err := supportWorkspace(ctx, q, actor, sessionID, constants.SupportRespond)
		if err != nil {
			return err
		}
		if err := q.CreateSupportNote(ctx, admindbgen.CreateSupportNoteParams{
			WorkspaceID: session.WorkspaceID, OperatorID: actor, Body: body,
		}); err != nil {
			return err
		}
		return q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
			ActorID: actor, Action: "support.note_added", Target: session.WorkspaceID.String(), Reason: session.Reason,
		})
	})
}

func ReadSupportNotes(ctx context.Context, service *administration.Service, actor, sessionID uuid.UUID) ([]SupportNote, error) {
	result := []SupportNote{}
	err := service.Store.Transaction(ctx, func(q *admindbgen.Queries, _ *dbgen.Queries, _ pgx.Tx) error {
		session, err := supportWorkspace(ctx, q, actor, sessionID, constants.SupportRead)
		if err != nil {
			return err
		}
		notes, err := q.ListSupportNotes(ctx, session.WorkspaceID)
		if err != nil {
			return err
		}
		for _, note := range notes {
			result = append(result, SupportNote{ID: note.ID.String(), OperatorID: note.OperatorID.String(),
				Body: note.Body, CreatedAt: note.CreatedAt})
		}
		return q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
			ActorID: actor, Action: "support.notes_viewed", Target: session.WorkspaceID.String(), Reason: session.Reason,
		})
	})
	return result, err
}
