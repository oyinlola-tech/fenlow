package queries

import (
	"context"
	"encoding/json"

	"fenlow/backend/internal/constants"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/services/administration"
)

func TrialCampaigns(ctx context.Context, service *administration.Service, principal administration.Principal) (json.RawMessage, error) {
	if !principal.Has(constants.TrialsRead) {
		return nil, appErrors.ErrForbidden
	}
	var data []byte
	err := service.Store.Pool.QueryRow(ctx, `SELECT COALESCE(json_agg(item ORDER BY item.starts_at DESC), '[]') FROM (
		SELECT c.*, (SELECT count(*) FROM users u WHERE u.created_at >= c.starts_at AND u.created_at < c.closes_at) AS registered_count,
		CASE WHEN c.status='closed' THEN
		(SELECT count(*) FROM trial_candidates t WHERE t.campaign_id=c.id)
		ELSE (SELECT count(*) FROM users u WHERE u.created_at >= c.starts_at AND u.created_at < c.closes_at
		AND u.verified_at IS NOT NULL AND u.verified_at < c.closes_at AND u.signup_security_passed
		AND NOT EXISTS (SELECT 1 FROM signup_eligibility_reviews r WHERE r.user_id=u.id AND r.excluded)
		AND NOT EXISTS (SELECT 1 FROM trial_awards a WHERE a.user_id=u.id)) END AS eligible_count,
		GREATEST(0,c.max_winners-(SELECT count(*) FROM trial_awards a WHERE a.campaign_id=c.id AND a.status <> 'disqualified')) AS remaining_slots,
		(SELECT count(*) FROM trial_awards a WHERE a.campaign_id=c.id AND a.status <> 'disqualified') AS winner_count,
		(SELECT COALESCE(json_agg(to_jsonb(a) || jsonb_build_object('email',u.email,'name',u.display_name)), '[]') FROM trial_awards a JOIN users u ON u.id=a.user_id WHERE a.campaign_id=c.id) AS awards,
		(SELECT COALESCE(json_agg(signal), '[]') FROM (
			SELECT DISTINCT u.id, u.email, COALESCE(r.excluded,false) AS excluded, r.reason
			FROM signup_risk_signals s JOIN users u ON u.id=s.user_id
			LEFT JOIN signup_eligibility_reviews r ON r.user_id=u.id
			WHERE u.created_at >= c.starts_at AND u.created_at < c.closes_at
			ORDER BY u.id LIMIT 100
		) signal) AS review_signals,
		(SELECT COALESCE(json_agg(e ORDER BY e.created_at), '[]') FROM trial_events e WHERE e.campaign_id=c.id) AS events
		FROM trial_campaigns c
	) item`).Scan(&data)
	return data, err
}
