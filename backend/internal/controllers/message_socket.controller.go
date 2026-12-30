package controllers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fenlow/backend/internal/dtos"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/messaging/queries"
)

func (c *WorkspaceController) MessageSocket(w http.ResponseWriter, r *http.Request) {
	workspace, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	conversation := workspace
	if value := chi.URLParam(r, "conversation"); value != "" {
		conversation, err = uuid.Parse(value)
		if err != nil {
			fail(w, appErrors.ErrInvalid)
			return
		}
	}
	if c.Gateway == nil {
		fail(w, appErrors.ErrUnavailable)
		return
	}
	c.Gateway.ServeConversation(w, r, workspace, conversation, middleware.UserID(r.Context()))
}

func (c *WorkspaceController) ConversationHistory(w http.ResponseWriter, r *http.Request) {
	workspace, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	conversation, err := uuid.Parse(chi.URLParam(r, "conversation"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var after int64
	if raw := r.URL.Query().Get("after"); raw != "" {
		after, err = strconv.ParseInt(raw, 10, 64)
		if err != nil {
			fail(w, appErrors.ErrInvalid)
			return
		}
	}
	rows, err := queries.ConversationMessages(r.Context(), c.Store, workspace, conversation, middleware.UserID(r.Context()), after)
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]dtos.Message, 0, len(rows))
	for _, row := range rows {
		result = append(result, dtos.MessageFrom(row))
	}
	if err := queries.AttachMessageDetails(r.Context(), c.Store, workspace, conversation, result); err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}
