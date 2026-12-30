package controllers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/billing/commands"
	"fenlow/backend/internal/services/billing/queries"
)

func (c *BillingController) UploadLimits(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	actor := middleware.UserID(r.Context())
	if r.Method == http.MethodGet {
		limits, err := queries.GetUploadLimits(r.Context(), c.Service.Store, id, actor)
		if err != nil {
			fail(w, err)
			return
		}
		respond(w, http.StatusOK, limits)
		return
	}
	var limits billing.UploadLimits
	if !decode(w, r, &limits) {
		return
	}
	err = commands.SetUploadLimits(r.Context(), c.Service.Store, id, actor, middleware.SessionToken(r), limits)
	if errors.Is(err, appErrors.ErrPasskeyRequired) {
		respond(w, http.StatusForbidden, map[string]string{"error": "sensitive_verification_required"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, limits)
}
