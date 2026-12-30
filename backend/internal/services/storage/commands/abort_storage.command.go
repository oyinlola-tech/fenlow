package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/databases/storagedbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/services/workspaces"
)

func AbortStorage(ctx context.Context, store *repositories.Store, workspaceID, actorID, reservationID uuid.UUID) error {
	return store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := q.LockWorkspace(ctx, workspaceID); errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrForbidden
		} else if err != nil {
			return err
		}
		if err := workspaces.RequireMembership(ctx, q, workspaceID, actorID, false); err != nil {
			return err
		}
		storage := storagedbgen.New(tx)
		reservation, err := storage.GetStorageReservation(ctx, storagedbgen.GetStorageReservationParams{WorkspaceID: workspaceID, ID: reservationID})
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		if err != nil {
			return err
		}
		if reservation.ActorID != actorID {
			member, err := q.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: workspaceID, UserID: actorID})
			if err != nil {
				return err
			}
			if !enums.Role(member.Role).CanManageLibrary() {
				return appErrors.ErrForbidden
			}
		}
		if reservation.Status == "aborted" || reservation.Status == "expired" {
			return nil
		}
		count, err := storage.AbortStorageReservation(ctx, storagedbgen.AbortStorageReservationParams{WorkspaceID: workspaceID, ID: reservationID})
		if err != nil {
			return err
		}
		if count == 0 {
			return appErrors.ErrConflict
		}
		return q.AddAuditLog(ctx, dbgen.AddAuditLogParams{WorkspaceID: workspaceID, ActorID: actorID, Action: "storage.reservation_aborted"})
	})
}
