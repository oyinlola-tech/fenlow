package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/requestmeta"
	"fenlow/backend/internal/services/auth/queries"
)

type userKey struct{}

func UserID(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(userKey{}).(uuid.UUID)
	return id
}
func Session(store *repositories.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := SessionToken(r)
			id, err := queries.SessionUser(r.Context(), store, token)
			if err != nil {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
			if meta := requestmeta.From(r.Context()); meta != nil {
				meta.Actor = id
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, id)))
		})
	}
}

func SessionToken(r *http.Request) string {
	if header := r.Header.Get("Authorization"); strings.HasPrefix(header, "Bearer ") {
		return strings.TrimPrefix(header, "Bearer ")
	}
	if cookie, err := r.Cookie("fenlow_session"); err == nil {
		return cookie.Value
	}
	return ""
}
