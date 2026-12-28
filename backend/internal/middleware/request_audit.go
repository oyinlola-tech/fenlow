package middleware

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/observability"
	"fenlow/backend/internal/databases/dbgen"
	"fenlow/backend/internal/repositories"
	"fenlow/backend/internal/requestmeta"
)

var metadataPattern = regexp.MustCompile(`^[a-zA-Z0-9._+ /-]{0,80}$`)

func safeMetadata(value string) string {
	if !metadataPattern.MatchString(value) {
		return ""
	}
	return value
}

func sourceAllowed(source requestmeta.Source, path string, r *http.Request, config configs.RequestSecurity) bool {
	admin := strings.HasPrefix(path, "/v1/admin/")
	public := strings.HasPrefix(path, "/v1/shares/") || strings.HasPrefix(path, "/v1/upload-requests/")
	if source == requestmeta.AdminDesktop {
		return admin
	}
	if admin {
		return false
	}
	if source == requestmeta.PublicClient {
		return public
	}
	if source == requestmeta.InternalService {
		if config.ServiceIdentity == "" || r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
			return false
		}
		for _, uri := range r.TLS.VerifiedChains[0][0].URIs {
			if uri.String() == config.ServiceIdentity {
				return true
			}
		}
		return false
	}
	return source == requestmeta.Web || source == requestmeta.Mobile || source == requestmeta.Desktop
}

func RequestAudit(store *repositories.Store, config configs.RequestSecurity) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/v1/") || r.URL.Path == "/v1/payments/bachs/webhook" || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}
			source := requestmeta.Source(r.Header.Get("X-Fenlow-Client"))
			if source == "" && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") && r.Header.Get("Origin") != "" {
				source = requestmeta.Web
			}
			version := safeMetadata(r.Header.Get("X-Fenlow-App-Version"))
			platform := safeMetadata(r.Header.Get("X-Fenlow-Platform"))
			if source == requestmeta.Web && websocketUpgrade(r) && r.Header.Get("Origin") != "" {
				version = safeMetadata(r.URL.Query().Get("client_version"))
				platform = safeMetadata(r.URL.Query().Get("client_platform"))
			}
			if !source.Valid() || version == "" || platform == "" ||
				!config.AcceptsVersion(version) || !sourceAllowed(source, r.URL.Path, r, config) {
				id := uuid.NewString()
				w.Header().Set("X-Fenlow-Request-ID", id)
				_, err := store.Pool.Exec(r.Context(), `INSERT INTO request_audit
					(id,source,method,route,started_at,status,duration_ms,decision)
					VALUES ($1,NULL,$2,'unclassified',now(),403,0,'source_denied')`, id, r.Method)
				if err != nil {
					slog.Error("request rejection audit failed", "request_id", id)
				}
				http.Error(w, "invalid request source", http.StatusForbidden)
				return
			}
			id := uuid.NewString()
			r.Header.Set("X-Request-Id", id)
			meta := &requestmeta.Request{ID: id, Source: source, Started: time.Now().UTC(),
				Version: version, Platform: platform}
			if origin, err := url.Parse(r.Header.Get("Origin")); err == nil && origin.Host != "" && origin.User == nil && len(r.Header.Get("Origin")) <= 255 {
				meta.Origin = origin.Scheme + "://" + origin.Host

			}
			meta.Hostname = r.Host
			if host, _, err := net.SplitHostPort(r.Host); err == nil {
				meta.Hostname = host
			}
			if len(meta.Hostname) > 255 {
				meta.Hostname = ""
			}
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			ipHash := requestmeta.Fingerprint(store.MessageKey, "ip", ip)
			meta.Installation = requestmeta.Fingerprint(store.MessageKey, "installation", safeMetadata(r.Header.Get("X-Fenlow-Device-ID")))
			_, err = store.Pool.Exec(r.Context(), `INSERT INTO request_audit
				(id,source,method,app_version,platform,installation_hash,ip_hash,origin,hostname,started_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, source, r.Method, meta.Version, meta.Platform,
				meta.Installation, ipHash, meta.Origin, meta.Hostname, meta.Started)
			if err != nil {
				http.Error(w, "audit unavailable", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("X-Fenlow-Request-ID", id)
			wrapped := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(wrapped, r.WithContext(requestmeta.With(r.Context(), meta)))

			status := wrapped.Status()
			if status == 0 {
				status = http.StatusOK
				if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
					status = http.StatusSwitchingProtocols
				}
			}
			route := "unmatched"
			if ctx := chi.RouteContext(r.Context()); ctx != nil && ctx.RoutePattern() != "" {
				route = ctx.RoutePattern()
			}
			observability.Default.ObserveRequest(route, r.Method, status, time.Since(meta.Started))
			var actor, workspace any
			if meta.Actor != uuid.Nil {
				actor = meta.Actor
			}
			if meta.Workspace != uuid.Nil {
				workspace = meta.Workspace
			}
			decision := meta.Decision
			if decision == "" {
				switch status {
				case http.StatusTooManyRequests:
					decision = "rate_limited"
				case http.StatusUnauthorized, http.StatusForbidden:
					decision = "access_denied"
				default:
					decision = "observed"
				}
			}
			authOutcome := meta.AuthOutcome
			_, protected := authActions[r.URL.Path]
			if (protected || r.URL.Path == "/v1/admin/login") && r.Method == http.MethodPost && authOutcome == "" {
				switch {
				case status >= 400:
					authOutcome = "failed"
				case status >= 200 && status < 300:
					authOutcome = "completed"
				default:
					authOutcome = "other"
				}
			}
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
			defer cancel()
			if meta.Actor != uuid.Nil && strings.HasPrefix(r.URL.Path, "/v1/workspaces/") {
				if id, parseErr := uuid.Parse(chi.URLParam(r, "id")); parseErr == nil {
					if _, membershipErr := store.Queries.GetMembership(ctx, dbgen.GetMembershipParams{WorkspaceID: id, UserID: meta.Actor}); membershipErr == nil {
						workspace = id
					}
				}
			}
			_, err = store.Pool.Exec(ctx, `UPDATE request_audit SET route=$2,actor_id=$3,workspace_id=$4,
				status=$5,duration_ms=$6,decision=$7,challenge_action=$8,challenge_outcome=$9,auth_outcome=$10,challenge_reason=$11,hostname_validation=$12,rate_limit=$13,abuse_result=$14 WHERE id=$1`,
				id, route, actor, workspace, status, time.Since(meta.Started).Milliseconds(), decision, meta.Action, meta.Challenge, authOutcome, meta.ChallengeReason, meta.HostnameValidation, meta.RateLimit, meta.Abuse)
			if err != nil {
				slog.Error("request audit completion failed", "request_id", id)
			}
		})
	}
}
