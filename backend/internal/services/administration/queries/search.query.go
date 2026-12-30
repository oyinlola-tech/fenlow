package queries

import (
	"context"
	"strings"
	"time"

	"fenlow/backend/internal/constants"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
)

type CustomerResult struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

type SearchResults struct {
	Users      []CustomerResult `json:"users"`
	Workspaces []CustomerResult `json:"workspaces"`
}

func SearchCustomers(ctx context.Context, service *administration.Service, principal administration.Principal, term string) (SearchResults, error) {
	term = strings.TrimSpace(term)
	if len(term) < 2 || len(term) > constants.StaffSearchMaxLength {
		return SearchResults{}, appErrors.ErrInvalid
	}
	if !principal.Has(constants.UsersRead) && !principal.Has(constants.WorkspacesRead) {
		return SearchResults{}, appErrors.ErrForbidden
	}
	result := SearchResults{Users: []CustomerResult{}, Workspaces: []CustomerResult{}}
	if principal.Has(constants.UsersRead) {
		users, err := service.Store.Queries.SearchCustomerUsers(ctx, term)
		if err != nil {
			return result, err
		}
		for _, user := range users {
			result.Users = append(result.Users, CustomerResult{ID: user.ID.String(), Name: user.DisplayName, Email: user.Email})
		}
	}
	if principal.Has(constants.WorkspacesRead) {
		workspaces, err := service.Store.Queries.SearchCustomerWorkspaces(ctx, term)
		if err != nil {
			return result, err
		}
		for _, workspace := range workspaces {
			result.Workspaces = append(result.Workspaces, CustomerResult{ID: workspace.ID.String(), Name: workspace.Name})
		}
	}
	return result, nil
}

type AuditEvent struct {
	ID        string `json:"id"`
	ActorID   string `json:"actorId"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Reason    string `json:"reason"`
	CreatedAt string `json:"createdAt"`
}

func StaffAudit(ctx context.Context, service *administration.Service, principal administration.Principal) ([]AuditEvent, error) {
	if !principal.Has(constants.AuditRead) {
		return nil, appErrors.ErrForbidden
	}
	rows, err := service.Store.Queries.GetStaffAudit(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]AuditEvent, 0, len(rows))
	for _, row := range rows {
		result = append(result, AuditEvent{ID: row.ID.String(), ActorID: row.ActorID.String(), Action: row.Action,
			Target: row.Target, Reason: row.Reason, CreatedAt: row.CreatedAt.Format(time.RFC3339)})
	}
	return result, nil
}
