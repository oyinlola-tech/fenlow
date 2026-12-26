package controllers

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/middleware"
	"fenlow/backend/internal/payments"
	"fenlow/backend/internal/services/billing"
	"fenlow/backend/internal/services/billing/commands"
	"fenlow/backend/internal/services/billing/queries"
)

type BillingController struct {
	Service *billing.Service
}

func (c *BillingController) Overview(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	result, err := queries.GetBilling(r.Context(), c.Service, id, middleware.UserID(r.Context()), r.URL.Query().Get("country"))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, result)
}

func (c *BillingController) Checkout(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	var input struct {
		Purpose string `json:"purpose"`
		Country string `json:"country"`
	}
	if !decode(w, r, &input) {
		return
	}
	var result payments.Checkout
	if input.Purpose == "subscription" {
		result, err = commands.StartSubscription(r.Context(), c.Service, id, middleware.UserID(r.Context()), input.Country, middleware.SessionToken(r))
	} else if input.Purpose == "subscription_portal" {
		result, err = commands.SubscriptionPortal(r.Context(), c.Service, id, middleware.UserID(r.Context()), middleware.SessionToken(r))
	} else {
		result, err = commands.CreateCheckout(r.Context(), c.Service, id, middleware.UserID(r.Context()), input.Purpose, input.Country, middleware.SessionToken(r))
	}
	if errors.Is(err, appErrors.ErrPasskeyRequired) {
		respond(w, http.StatusForbidden, map[string]string{"error": "sensitive_verification_required"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusCreated, map[string]any{"url": result.URL, "sandbox": result.Sandbox})
}

func (c *BillingController) Webhook(w http.ResponseWriter, r *http.Request) {
	if c.Service.Provider == nil {
		fail(w, appErrors.ErrUnavailable)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		fail(w, appErrors.ErrInvalid)
		return
	}
	if provider, ok := c.Service.Provider.(payments.Subscriptions); ok {
		subscription, err := provider.ReadSubscriptionEvent(r.Context(), r.Header.Get("X-Bachs-Signature-V2"), body, time.Now())
		if err != nil {
			fail(w, appErrors.ErrUnauthenticated)
			return
		}
		if subscription != nil {
			if err := commands.ApplySubscriptionEvent(r.Context(), c.Service, *subscription); err != nil {
				fail(w, err)
				return
			}
			respond(w, http.StatusOK, nil)
			return
		}
	}
	event, paid, err := c.Service.Provider.VerifyEvent(r.Header.Get("X-Bachs-Signature-V2"), body, time.Now())
	if err != nil {
		fail(w, appErrors.ErrUnauthenticated)
		return
	}
	if paid {
		if err := commands.ApplyPaidEvent(r.Context(), c.Service, event); err != nil {
			fail(w, err)
			return
		}
	}
	respond(w, http.StatusOK, nil)
}
