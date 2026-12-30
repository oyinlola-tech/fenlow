package commands

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/services/administration"
)

func BeginEnrollment(ctx context.Context, service *administration.Service, token, password string) (string, error) {
	var secret string
	err := service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, _ pgx.Tx) error {
		invite, _, err := enrollmentIdentity(ctx, service, q, users, token, password)
		if err != nil {
			return err
		}
		raw, err := lib.Open(service.Config.Key, invite.SecretCiphertext)
		if err != nil {
			return err
		}
		secret = lib.EncodeMFASecret(raw)
		return nil
	})
	return secret, err
}

func CompleteEnrollment(ctx context.Context, service *administration.Service, token, password, code string) error {
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, tx pgx.Tx) error {
		if err := q.LockStaffAdministration(ctx); err != nil {
			return err
		}
		invite, user, err := enrollmentIdentity(ctx, service, q, users, token, password)
		if err != nil {
			return err
		}
		secret, err := lib.Open(service.Config.Key, invite.SecretCiphertext)
		if err != nil {
			return err
		}
		counter, valid := lib.VerifyMFA(secret, code, -1, time.Now())
		if !valid {
			return appErrors.ErrUnauthenticated
		}
		if err := q.CreateStaffAccount(ctx, admindbgen.CreateStaffAccountParams{
			UserID: user.ID, Role: invite.Role, SecretCiphertext: invite.SecretCiphertext, LastCounter: counter,
		}); err != nil {
			return err
		}
		for _, permission := range invite.Permissions {
			if err := q.AssignStaffPermission(ctx, admindbgen.AssignStaffPermissionParams{
				UserID: user.ID, Permission: permission,
			}); err != nil {
				return err
			}
		}
		if err := q.ConsumeStaffInvite(ctx, lib.TokenHash(token)); err != nil {
			return err
		}
		return recordAction(ctx, service, q, tx, user.ID, "staff.enrolled", user.ID.String(), "Invitation accepted with MFA")
	})
}

func enrollmentIdentity(ctx context.Context, service *administration.Service, q *admindbgen.Queries,
	users *dbgen.Queries, token, password string) (admindbgen.StaffInvite, dbgen.User, error) {
	if token == "" || len(password) > 128 {
		return admindbgen.StaffInvite{}, dbgen.User{}, appErrors.ErrUnauthenticated
	}
	invite, err := q.GetStaffInviteForUpdate(ctx, lib.TokenHash(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return invite, dbgen.User{}, appErrors.ErrUnauthenticated
	}
	if err != nil {
		return invite, dbgen.User{}, err
	}
	inviter, err := q.GetStaffByIDForUpdate(ctx, invite.InvitedBy)
	if err != nil || inviter.Role != string(enums.SuperAdmin) {
		return invite, dbgen.User{}, appErrors.ErrForbidden
	}
	user, err := users.GetUserByEmail(ctx, invite.Email)
	if err != nil {
		return invite, user, err
	}
	if !user.VerifiedAt.Valid || !lib.CheckPassword(password, user.PasswordHash) {
		return invite, user, appErrors.ErrUnauthenticated
	}
	if _, err := q.GetAnyStaffAccount(ctx, user.ID); err == nil {
		return invite, user, appErrors.ErrConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return invite, user, err
	}
	return invite, user, nil
}
