package controllers

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	"fenlow/backend/internal/enums"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/requestmeta"
	"fenlow/backend/internal/services/administration"
	"fenlow/backend/internal/services/administration/commands"
	"fenlow/backend/internal/services/administration/queries"
)

type StaffController struct {
	Service *administration.Service
}

func staffToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(header, "Bearer ")
}

func (c *StaffController) principal(w http.ResponseWriter, r *http.Request) (administration.Principal, bool) {
	principal, err := queries.StaffPrincipal(r.Context(), c.Service.Store.Queries, staffToken(r))
	if err != nil {
		fail(w, err)
		return administration.Principal{}, false
	}
	if meta := requestmeta.From(r.Context()); meta != nil {
		meta.Actor, _ = uuid.Parse(principal.ID)
	}
	return principal, true
}

func (c *StaffController) Login(w http.ResponseWriter, r *http.Request) {
	var input dtos.StaffLoginRequest
	if !decode(w, r, &input) {
		return
	}
	token, principal, err := commands.Login(r.Context(), c.Service, input.Email, input.Password, input.Code)
	if err != nil {
		fail(w, err)
		return
	}
	if id, err := uuid.Parse(principal.ID); err == nil {
		requestmeta.Authenticated(r.Context(), id)
	}
	respond(w, http.StatusOK, map[string]any{"token": token, "principal": principal})
}

func (c *StaffController) Logout(w http.ResponseWriter, r *http.Request) {
	if _, ok := c.principal(w, r); !ok {
		return
	}
	if err := commands.Logout(r.Context(), c.Service, staffToken(r)); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *StaffController) BeginEnrollment(w http.ResponseWriter, r *http.Request) {
	var input dtos.StaffEnrollmentRequest
	if !decode(w, r, &input) {
		return
	}
	secret, err := commands.BeginEnrollment(r.Context(), c.Service, input.Token, input.Password)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, map[string]string{"secret": secret})
}

func (c *StaffController) CompleteEnrollment(w http.ResponseWriter, r *http.Request) {
	var input dtos.StaffEnrollmentRequest
	if !decode(w, r, &input) {
		return
	}
	if err := commands.CompleteEnrollment(r.Context(), c.Service, input.Token, input.Password, input.Code); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *StaffController) Overview(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	result, err := queries.PlatformOverview(r.Context(), c.Service, principal)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}

func (c *StaffController) Staff(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	members, permissions, err := queries.ListStaff(r.Context(), c.Service, principal)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, map[string]any{"members": members, "permissions": permissions})
}

func staffProof(input dtos.StaffProof) commands.Proof {
	return commands.Proof{Password: input.Password, Code: input.Code, Reason: input.Reason, Confirmation: input.Confirmation}
}

func (c *StaffController) Invite(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	actor, err := uuid.Parse(principal.ID)
	if err != nil {
		fail(w, appErrors.ErrForbidden)
		return
	}
	var input dtos.StaffInviteRequest
	if !decode(w, r, &input) {
		return
	}
	if err := commands.InviteStaff(r.Context(), c.Service, actor, input.Email, enums.StaffRole(input.Role),
		input.Permissions, staffProof(input.Proof)); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusAccepted, nil)
}

func (c *StaffController) Revoke(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	actor, actorErr := uuid.Parse(principal.ID)
	target, targetErr := uuid.Parse(chi.URLParam(r, "id"))
	if actorErr != nil || targetErr != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input dtos.StaffProof
	if !decode(w, r, &input) {
		return
	}
	if err := commands.RevokeStaff(r.Context(), c.Service, actor, target, staffProof(input)); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil)
}

func (c *StaffController) Search(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	result, err := queries.SearchCustomers(r.Context(), c.Service, principal, r.URL.Query().Get("q"))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}

func (c *StaffController) Audit(w http.ResponseWriter, r *http.Request) {
	principal, ok := c.principal(w, r)
	if !ok {
		return
	}
	result, err := queries.StaffAudit(r.Context(), c.Service, principal)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}
