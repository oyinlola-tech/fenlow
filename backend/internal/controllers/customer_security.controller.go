package controllers

import (
	"net/http"

	"fenlow/backend/internal/middleware"
)

func (c *AuthController) CustomerSecurity(w http.ResponseWriter, r *http.Request) {
	enabled, err := c.Auth.CustomerSecurity(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	passkey, err := c.Auth.HasPasskey(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	respond(w, http.StatusOK, map[string]bool{"authenticatorEnabled": enabled, "passkeyEnabled": passkey})
}

func (c *AuthController) BeginCustomerMFA(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
		Proof    string `json:"proof"`
	}
	if !decode(w, r, &input) {
		return
	}
	uri, err := c.Auth.BeginCustomerMFA(r.Context(), middleware.UserID(r.Context()), input.Password, input.Proof)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, http.StatusOK, map[string]string{"uri": uri})
}

func (c *AuthController) ConfirmCustomerMFA(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Code string `json:"code"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Auth.ConfirmCustomerMFA(r.Context(), middleware.UserID(r.Context()), input.Code); err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "fenlow_session", Path: "/", HttpOnly: true, Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) DisableCustomerMFA(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
		Code     string `json:"code"`
		Proof    string `json:"proof"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Auth.DisableCustomerMFA(r.Context(), middleware.UserID(r.Context()), input.Password, input.Code, input.Proof); err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "fenlow_session", Path: "/", HttpOnly: true, Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	respond(w, http.StatusNoContent, nil)
}

func (c *AuthController) ChangeCustomerPassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
		Next     string `json:"nextPassword"`
		Code     string `json:"code"`
		Proof    string `json:"proof"`
	}
	if !decode(w, r, &input) {
		return
	}
	if err := c.Auth.ChangeCustomerPassword(r.Context(), middleware.UserID(r.Context()), input.Password, input.Next, input.Code, input.Proof); err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "fenlow_session", Path: "/", HttpOnly: true, Secure: c.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	respond(w, http.StatusNoContent, nil)
}
