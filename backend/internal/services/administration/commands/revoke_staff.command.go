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

func RevokeStaff(ctx context.Context, service *administration.Service, actor, target uuid.UUID, proof Proof) error {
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
			if !principal.Has(constants.SuperAdminsManage) {
				return appErrors.ErrForbidden
			}
			count, err := q.CountActiveSuperAdmins(ctx)
			if err != nil {
				return err
			}
			if count <= 1 {
				return appErrors.ErrForbidden
			}
		}
		if err := q.RevokeStaffAccount(ctx, target); err != nil {
			return err
		}
		if err := q.RevokeStaffSessions(ctx, target); err != nil {
			return err
		}
		return recordAction(ctx, service, q, tx, actor, "staff.revoked", target.String(), proof.Reason)
	})
}
