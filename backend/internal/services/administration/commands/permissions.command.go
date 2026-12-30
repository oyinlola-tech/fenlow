package commands

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
)

func SetPermissions(ctx context.Context, service *administration.Service, actor, target uuid.UUID,
	permissions []string, proof Proof) error {
	if actor == target {
		return appErrors.ErrForbidden
	}
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if err := q.LockStaffAdministration(ctx); err != nil {
			return err
		}
		principal, err := verifyStepUp(ctx, service, q, users, actor, constants.AdminsManage, proof)
		if err != nil {
			return err
		}
		if principal.Role != string(enums.SuperAdmin) {
			return appErrors.ErrForbidden
		}
		account, err := q.GetStaffByIDForUpdate(ctx, target)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrNotFound
		}
		if err != nil {
			return err
		}
		if account.Role == string(enums.SuperAdmin) {
			return appErrors.ErrForbidden
		}
		if err := validatePermissions(ctx, q, permissions); err != nil {
			return err
		}
		if err := q.DeleteStaffPermissions(ctx, target); err != nil {
			return err
		}
		for _, permission := range permissions {
			if err := q.AssignStaffPermission(ctx, admindbgen.AssignStaffPermissionParams{
				UserID: target, Permission: permission,
			}); err != nil {
				return err
			}
		}
		if err := q.RevokeStaffSessions(ctx, target); err != nil {
			return err
		}
		return recordAction(ctx, service, q, tx, actor, "staff.permissions_updated", target.String(), proof.Reason)
	})
}
