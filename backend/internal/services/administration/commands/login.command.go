package commands

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/administration/queries"
	"fenlow/backend/internal/validators"
)

func Login(ctx context.Context, service *administration.Service, email, password, code string) (string, administration.Principal, error) {
	email, err := validators.Email(email)
	if err != nil || len(password) > 128 {
		return "", administration.Principal{}, appErrors.ErrUnauthenticated
	}
	var token string
	var principal administration.Principal
	err = service.Store.Transaction(ctx, func(q *admindbgen.Queries, users *dbgen.Queries, _ pgx.Tx) error {
		account, err := q.GetStaffForUpdate(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			lib.CheckPassword(password, service.DummyHash)
			return appErrors.ErrUnauthenticated
		}
		if err != nil {
			return err
		}
		user, err := users.GetUserByID(ctx, account.UserID)
		if err != nil {
			return err
		}
		if !lib.CheckPassword(password, user.PasswordHash) {
			return appErrors.ErrUnauthenticated
		}
		secret, err := lib.Open(service.Config.Key, account.SecretCiphertext)
		if err != nil {
			return err
		}
		counter, valid := lib.VerifyMFA(secret, code, account.LastCounter, time.Now())
		if !valid {
			return appErrors.ErrUnauthenticated
		}
		tokenValue, hash, err := lib.NewToken()
		if err != nil {
			return err
		}
		if err := q.SetStaffCounter(ctx, admindbgen.SetStaffCounterParams{UserID: account.UserID, LastCounter: counter}); err != nil {
			return err
		}
		if err := q.CreateStaffSession(ctx, admindbgen.CreateStaffSessionParams{
			TokenHash: hash, UserID: account.UserID, ExpiresAt: time.Now().Add(constants.StaffSessionDuration),
		}); err != nil {
			return err
		}
		if err := q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
			ActorID: account.UserID, Action: "staff.login", Target: account.UserID.String(), Reason: "MFA sign-in",
		}); err != nil {
			return err
		}
		principal, err = queries.AccountPrincipal(ctx, q, account.UserID, account.Role)
		token = tokenValue
		return err
	})
	return token, principal, err
}

func Logout(ctx context.Context, service *administration.Service, token string) error {
	return service.Store.Transaction(ctx, func(q *admindbgen.Queries, _ *dbgen.Queries, _ pgx.Tx) error {
		hash := lib.TokenHash(token)
		account, err := q.GetStaffSession(ctx, hash)
		if errors.Is(err, pgx.ErrNoRows) {
			return appErrors.ErrUnauthenticated
		}
		if err != nil {
			return err
		}
		if err := q.RevokeStaffSession(ctx, hash); err != nil {
			return err
		}
		if err := q.RevokeOperatorSupportSessions(ctx, account.UserID); err != nil {
			return err
		}
		return q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
			ActorID: account.UserID, Action: "staff.logout", Target: account.UserID.String(), Reason: "Staff sign-out",
		})
	})
}
