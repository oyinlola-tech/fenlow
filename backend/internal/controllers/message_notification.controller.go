package controllers

import (
	"net/http"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/messaging/commands"
	"fenlow/backend/internal/services/messaging/queries"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (c *WorkspaceController) MessageNotifications(w http.ResponseWriter, r *http.Request) {
	workspace, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var before *uuid.UUID
	if raw := r.URL.Query().Get("before"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			fail(w, appErrors.ErrInvalid)
			return
		}
		before = &id
	}
	rows, err := queries.NotificationInbox(r.Context(), c.Store, workspace, middleware.UserID(r.Context()), before)
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, rows)
}

func (c *WorkspaceController) ReadMessageNotification(w http.ResponseWriter, r *http.Request) {
	workspace, e1 := uuid.Parse(chi.URLParam(r, "id"))
	notification, e2 := uuid.Parse(chi.URLParam(r, "notification"))
	if e1 != nil || e2 != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if err := commands.ReadNotification(r.Context(), c.Store, workspace, middleware.UserID(r.Context()), notification); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *WorkspaceController) SetConversationMuted(w http.ResponseWriter, r *http.Request) {
	workspace, e1 := uuid.Parse(chi.URLParam(r, "id"))
	conversation, e2 := uuid.Parse(chi.URLParam(r, "conversation"))
	if e1 != nil || e2 != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input struct {
		Muted *bool `json:"muted"`
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Muted == nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if err := commands.SetConversationMuted(r.Context(), c.Store, workspace, conversation, middleware.UserID(r.Context()), *input.Muted); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *WorkspaceController) ConversationMuted(w http.ResponseWriter, r *http.Request) {
	workspace, e1 := uuid.Parse(chi.URLParam(r, "id"))
	conversation, e2 := uuid.Parse(chi.URLParam(r, "conversation"))
	if e1 != nil || e2 != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	muted, err := queries.ConversationMuted(r.Context(), c.Store, workspace, conversation, middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, struct {
		Muted bool `json:"muted"`
	}{Muted: muted})
}
