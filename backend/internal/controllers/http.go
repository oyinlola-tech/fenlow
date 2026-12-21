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
		fail(w, appErrors.ErrInvalid)
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		fail(w, appErrors.ErrInvalid)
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
		{appErrors.ErrInvalid, 400}, {appErrors.ErrUnauthenticated, 401}, {appErrors.ErrForbidden, 403},
		{appErrors.ErrNotFound, 404}, {appErrors.ErrConflict, 409}, {appErrors.ErrLimitReached, 409},
		{appErrors.ErrUnavailable, 503},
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
