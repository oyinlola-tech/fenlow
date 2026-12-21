package controllers

import (
	"fenlow/backend/internal/middleware"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/billing/commands"
	"fenlow/backend/internal/services/billing/queries"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"io"
	"net/http"
	"time"
)

type BillingController struct {
	Service *billing.Service
}

func (c *BillingController) Overview(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil { fail(w, appErrors.Invalid); return }
	result, err := queries.GetBilling(r.Context(), c.Service, id, middleware.UserID(r.Context()))
	if err != nil { fail(w, err); return }
	respond(w, http.StatusOK, result)
}

func (c *BillingController) Checkout(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil { fail(w, appErrors.Invalid); return }
	var input struct { Purpose string `json:"purpose"` }
	if !decode(w, r, &input) { return }
	result, err := commands.CreateCheckout(r.Context(), c.Service, id, middleware.UserID(r.Context()), input.Purpose)
	if err != nil { fail(w, err); return }
	respond(w, http.StatusCreated, map[string]any{"clientSecret": result.ClientSecret, "sandbox": result.Sandbox})
}

func (c *BillingController) Webhook(w http.ResponseWriter, r *http.Request) {
	if c.Service.Provider == nil { fail(w, appErrors.Unavailable); return }
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil { fail(w, appErrors.Invalid); return }
	event, paid, err := c.Service.Provider.VerifyEvent(r.Header.Get("X-Bachs-Signature-V2"), body, time.Now())
	if err != nil { fail(w, appErrors.Unauthenticated); return }
	if paid {
		if err := commands.ApplyPaidEvent(r.Context(), c.Service, event); err != nil { fail(w, err); return }
	}
	respond(w, http.StatusOK, nil)
}
