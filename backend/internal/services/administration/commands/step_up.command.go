package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/admindbgen"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/administration/queries"
)

type Proof struct {
	Password     string `json:"password"`
	Code         string `json:"code"`
	Reason       string `json:"reason"`
	Confirmation string `json:"confirmation"`
}

func verifyStepUp(ctx context.Context, service *administration.Service, q *admindbgen.Queries,
	users *dbgen.Queries, actor uuid.UUID, permission string, proof Proof) (administration.Principal, error) {
	reason := strings.TrimSpace(proof.Reason)
	if len(reason) < constants.StaffReasonMinLength || len(reason) > constants.StaffReasonMaxLength ||
		proof.Confirmation != constants.StaffConfirmAction || len(proof.Password) > 128 {
		return administration.Principal{}, appErrors.ErrInvalid
	}
	account, err := q.GetStaffByIDForUpdate(ctx, actor)
	if errors.Is(err, pgx.ErrNoRows) {
		return administration.Principal{}, appErrors.ErrForbidden
	}
	if err != nil {
		return administration.Principal{}, err
	}
	principal, err := queries.AccountPrincipal(ctx, q, account.UserID, account.Role)
	if err != nil || !principal.Has(permission) {
		return administration.Principal{}, appErrors.ErrForbidden
	}
	user, err := users.GetUserByID(ctx, actor)
	if err != nil {
		return administration.Principal{}, err
	}
	if !lib.CheckPassword(proof.Password, user.PasswordHash) {
		return administration.Principal{}, appErrors.ErrForbidden
	}
	secret, err := lib.Open(service.Config.Key, account.SecretCiphertext)
	if err != nil {
		return administration.Principal{}, err
	}
	counter, valid := lib.VerifyMFA(secret, proof.Code, account.LastCounter, time.Now())
	if !valid {
		return administration.Principal{}, appErrors.ErrForbidden
	}
	if err := q.SetStaffCounter(ctx, admindbgen.SetStaffCounterParams{UserID: actor, LastCounter: counter}); err != nil {
		return administration.Principal{}, err
	}
	return principal, nil
}

func recordAction(ctx context.Context, service *administration.Service, q *admindbgen.Queries,
	tx pgx.Tx, actor uuid.UUID, action, target, reason string) error {
	if err := q.AddStaffAudit(ctx, admindbgen.AddStaffAuditParams{
		ActorID: actor, Action: action, Target: target, Reason: strings.TrimSpace(reason),
	}); err != nil {
		return err
	}
	return service.Emails.Enqueue(ctx, tx, jobs.EmailMessage{
		To: service.Config.SecurityEmail, Subject: "Fenlow staff security event",
		Body: fmt.Sprintf("Action: %s\nOperator: %s\nTarget: %s\nReason: %s", action, actor, target, strings.TrimSpace(reason)),
	})
}
