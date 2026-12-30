package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/validators"
)

func InviteStaff(ctx context.Context, service *administration.Service, actor uuid.UUID,
	email string, role enums.StaffRole, permissions []string, proof Proof) error {
	email, err := validators.Email(email)
	if err != nil || !role.Valid() || (role == enums.SuperAdmin && len(permissions) != 0) {
		return appErrors.ErrInvalid
	}
	if permissions == nil {
		permissions = []string{}
	}
	token, hash, err := lib.NewToken()
	if err != nil {
		return err
	}
	secret, err := lib.NewMFASecret()
	if err != nil {
		return err
	}
	ciphertext, err := lib.Seal(service.Config.Key, secret)
	if err != nil {
		return err
	}
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if err := q.LockStaffAdministration(ctx); err != nil {
			return err
		}
		required := constants.AdminsManage
		if role == enums.SuperAdmin {
			required = constants.SuperAdminsCreate
		}
		principal, err := verifyStepUp(ctx, service, q, users, actor, required, proof)
		if err != nil {
			return err
		}
		if principal.Role != string(enums.SuperAdmin) {
			return appErrors.ErrForbidden
		}
		if err := validatePermissions(ctx, q, permissions); err != nil {
			return err
		}
		user, err := users.GetUserByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !user.VerifiedAt.Valid) {
			return appErrors.ErrInvalid
		}
		if err != nil {
			return err
		}
		if _, err := q.GetAnyStaffAccount(ctx, user.ID); err == nil {
			return appErrors.ErrConflict
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := q.CreateStaffInvite(ctx, admindbgen.CreateStaffInviteParams{
			TokenHash: hash, Email: email, Role: string(role), Permissions: permissions,
			SecretCiphertext: ciphertext, InvitedBy: actor, ExpiresAt: time.Now().Add(constants.StaffInviteDuration),
		}); err != nil {
			return err
		}
		if err := service.Emails.Enqueue(ctx, tx, jobs.EmailMessage{
			To: email, Subject: "Fenlow staff enrollment",
			Body: fmt.Sprintf("Open Fenlow Admin and enter this enrollment token: %s", token),
		}); err != nil {
			return err
		}
		return recordAction(ctx, service, q, tx, actor, "staff.invited", user.ID.String(), proof.Reason)
	})
}

func validatePermissions(ctx context.Context, q *admindbgen.Queries, requested []string) error {
	allowed, err := q.ListStaffPermissions(ctx)
	if err != nil {
		return err
	}
	registry := make(map[string]bool, len(allowed))
	for _, permission := range allowed {
		registry[permission] = true
	}
	for _, permission := range requested {
		if !registry[permission] {
			return appErrors.ErrInvalid
		}
		delete(registry, permission)
	}
	return nil
}
