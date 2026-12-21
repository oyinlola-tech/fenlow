package queries

import (
	"context"
	"fenlow/backend/internal/databases/admindbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/services/administration"
	"errors"
	"github.com/jackc/pgx/v5"
 "github.com/google/uuid"
)

func StaffPrincipal(ctx context.Context, q *admindbgen.Queries, token string) (administration.Principal, error) {
	if token == "" {
		return administration.Principal{}, appErrors.Unauthenticated
	}
	account, err := q.GetStaffSession(ctx, lib.TokenHash(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return administration.Principal{}, appErrors.Unauthenticated
	}
	if err != nil {
		return administration.Principal{}, err
	}
	return AccountPrincipal(ctx, q, account.UserID, account.Role)
}

func AccountPrincipal(ctx context.Context, q *admindbgen.Queries, userID uuid.UUID, role string) (administration.Principal, error) {
	var permissions []string
	var err error
	if role == string(enums.SuperAdmin) {
		permissions, err = q.ListStaffPermissions(ctx)
	} else {
		permissions, err = q.ListAssignedStaffPermissions(ctx, userID)
	}
	if err != nil {
		return administration.Principal{}, err
	}
	if permissions == nil {
		permissions = []string{}
	}
	return administration.Principal{ID: userID.String(), Role: role, Permissions: permissions}, nil
}
