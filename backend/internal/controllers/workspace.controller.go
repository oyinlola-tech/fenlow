package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/jobs"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/realtime"
	"fenlow/backend/internal/repositories"
	uploads "fenlow/backend/internal/services/uploads/commands"
	"fenlow/backend/internal/services/workspaces/commands"
	"fenlow/backend/internal/services/workspaces/queries"
	"fenlow/backend/internal/storage/routing"
)

type WorkspaceController struct {
	Archives      *jobs.ArchiveQueue
	SecureCookies bool
	Gateway       *realtime.Gateway
	Store         *repositories.Store
	Emails        jobs.EmailSender
	WebURL        string
	Realtime      *redis.Client
	Storage       *routing.Router
	Verifications uploads.VerificationQueue
}

func (c *WorkspaceController) Create(w http.ResponseWriter, r *http.Request) {
	var input dtos.WorkspaceRequest
	if !decode(w, r, &input) {
		return
	}
	workspace, err := commands.CreateWorkspace(r.Context(), c.Store, middleware.UserID(r.Context()), input.Name)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, dtos.WorkspaceFrom(workspace, "owner"))
}
func (c *WorkspaceController) List(w http.ResponseWriter, r *http.Request) {
	rows, err := queries.ListWorkspaces(r.Context(), c.Store, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]dtos.Workspace, 0, len(rows))
	for _, row := range rows {
		result = append(result, dtos.Workspace{ID: row.ID, Name: row.Name, Role: row.Role, TrialEndsAt: row.TrialEndsAt, CreatedAt: row.CreatedAt})
	}
	respond(w, http.StatusOK, result)
}
func (c *WorkspaceController) Invite(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input dtos.InviteRequest
	if !decode(w, r, &input) {
		return
	}
	err = commands.InviteMember(r.Context(), c.Store, c.Emails, c.WebURL, id, middleware.UserID(r.Context()), input.Email, enums.Role(input.Role))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, nil)
}
func (c *WorkspaceController) Accept(w http.ResponseWriter, r *http.Request) {
	var input dtos.TokenRequest
	if !decode(w, r, &input) {
		return
	}
	err := commands.AcceptInvitation(r.Context(), c.Store, middleware.UserID(r.Context()), input.Token)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *WorkspaceController) Members(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	rows, err := queries.ListMembers(r.Context(), c.Store, id, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		result = append(result, map[string]any{"id": row.UserID, "name": row.DisplayName, "email": row.Email, "role": row.Role})
	}
	respond(w, http.StatusOK, result)
}

func (c *WorkspaceController) ManageMember(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	targetID, err := uuid.Parse(chi.URLParam(r, "member"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var role *enums.Role
	if r.Method != http.MethodDelete {
		var input dtos.InviteRequest
		if !decode(w, r, &input) {
			return
		}
		value := enums.Role(input.Role)
		role = &value
	}
	err = commands.ManageMember(r.Context(), c.Store, workspaceID, middleware.UserID(r.Context()), targetID, role)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}
