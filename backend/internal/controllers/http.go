package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	appErrors "fenlow/backend/internal/errors"
)

func decode(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		fail(w, appErrors.Invalid)
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		fail(w, appErrors.Invalid)
		return false
	}
	return true
}
func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if value != nil {
		_ = json.NewEncoder(w).Encode(value)
	}
}
func fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal error"
	for _, entry := range []struct {
		err    error
		status int
	}{
		{appErrors.Invalid, 400}, {appErrors.Unauthenticated, 401}, {appErrors.Forbidden, 403},
		{appErrors.NotFound, 404}, {appErrors.Conflict, 409}, {appErrors.LimitReached, 409},
		{appErrors.Unavailable, 503},
	} {
		if errors.Is(err, entry.err) {
			status, message = entry.status, entry.err.Error()
			break
		}
	}
	if status == 500 {
		slog.Error("request failed", "error", err)
	}
	respond(w, status, map[string]string{"error": message})
}
