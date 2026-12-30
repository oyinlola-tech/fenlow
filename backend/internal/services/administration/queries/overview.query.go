package queries

import (
	"context"

	"fenlow/backend/internal/constants"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
)

type Overview struct {
	RegisteredUsers int64 `json:"registeredUsers"`
	Workspaces      int64 `json:"workspaces"`
}

func PlatformOverview(ctx context.Context, service *administration.Service, principal administration.Principal) (Overview, error) {
	if !principal.Has(constants.OperationsRead) {
		return Overview{}, appErrors.ErrForbidden
	}
	counts, err := service.Store.Queries.GetPlatformCounts(ctx)
	return Overview{RegisteredUsers: counts.RegisteredUsers, Workspaces: counts.Workspaces}, err
}

type StaffMember struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	Revoked bool   `json:"revoked"`
}

func ListStaff(ctx context.Context, service *administration.Service, principal administration.Principal) ([]StaffMember, []string, error) {
	if !principal.Has(constants.AdminsRead) {
		return nil, nil, appErrors.ErrForbidden
	}
	rows, err := service.Store.Queries.ListStaffAccounts(ctx)
	if err != nil {
		return nil, nil, err
	}
	members := make([]StaffMember, 0, len(rows))
	for _, row := range rows {
		members = append(members, StaffMember{ID: row.UserID.String(), Email: row.Email, Role: row.Role, Revoked: row.RevokedAt.Valid})
	}
	permissions, err := service.Store.Queries.ListStaffPermissions(ctx)
	return members, permissions, err
}
