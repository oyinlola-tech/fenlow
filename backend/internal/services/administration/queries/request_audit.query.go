package queries

import (
	"context"
	"encoding/json"
	"net"
	"time"

	"fenlow/backend/internal/constants"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/requestmeta"
	"fenlow/backend/internal/services/administration"
)

type RequestAuditFilter struct {
	From, Until                                                                      *time.Time
	Source, Actor, Workspace, Route, Status, Decision, Version, ID, IP, Installation string
}

func RequestAudit(ctx context.Context, service *administration.Service, principal administration.Principal, filter RequestAuditFilter) ([]json.RawMessage, error) {
	if !principal.Has(constants.RequestsRead) {
		return nil, appErrors.ErrForbidden
	}
	if filter.Source != "" && !requestmeta.Source(filter.Source).Valid() {
		return nil, appErrors.ErrInvalid
	}
	var ipHash, installationHash string
	if filter.IP != "" || filter.Installation != "" {
		if !principal.Has(constants.RequestsIdentifiers) {
			return nil, appErrors.ErrForbidden
		}
		if filter.IP != "" {
			ip := net.ParseIP(filter.IP)
			if ip == nil {
				return nil, appErrors.ErrInvalid
			}
			ipHash = requestmeta.Fingerprint(service.RequestFingerprintKey, "ip", ip.String())
		}
		if filter.Installation != "" {
			if len(filter.Installation) > 80 {
				return nil, appErrors.ErrInvalid
			}
			installationHash = requestmeta.Fingerprint(service.RequestFingerprintKey, "installation", filter.Installation)
		}
		if (filter.IP != "" && ipHash == "") || (filter.Installation != "" && installationHash == "") {
			return nil, appErrors.ErrUnavailable
		}
	}
	rows, err := service.Store.Pool.Query(ctx, `
		SELECT row_to_json(a) FROM (
			SELECT id, source, method, route, actor_id, workspace_id, app_version, platform,
				origin, hostname, started_at, status, duration_ms, decision, challenge_action, challenge_outcome, auth_outcome, challenge_reason, hostname_validation, rate_limit, abuse_result
			FROM request_audit
			WHERE ($1::timestamptz IS NULL OR started_at >= $1)
			AND ($2::timestamptz IS NULL OR started_at < $2)
			AND ($3 = '' OR source = $3)
			AND ($4 = '' OR actor_id::text = $4)
			AND ($5 = '' OR workspace_id::text = $5)
			AND ($6 = '' OR route = $6)
			AND ($7 = '' OR status::text = $7)
			AND ($8 = '' OR decision = $8)
			AND ($9 = '' OR app_version = $9)
			AND ($10 = '' OR id::text = $10)
 AND ($11 = '' OR ip_hash = $11)
 AND ($12 = '' OR installation_hash = $12)
			ORDER BY started_at DESC LIMIT 100
		) a`, filter.From, filter.Until, filter.Source, filter.Actor, filter.Workspace, filter.Route,
		filter.Status, filter.Decision, filter.Version, filter.ID, ipHash, installationHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []json.RawMessage{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		result = append(result, json.RawMessage(raw))
	}
	return result, rows.Err()
}
