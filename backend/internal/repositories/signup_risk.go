package repositories

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func LockSignupAddress(ctx context.Context, tx pgx.Tx, email string) error {
	local, domain, _ := strings.Cut(email, "@")
	base, _, _ := strings.Cut(local, "+")
	if base == "" {
		base = local
	}
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 714209334))", base+"@"+domain)
	return err
}

func RecordSimilarSignup(ctx context.Context, tx pgx.Tx, user uuid.UUID, email string) error {
	local, _, _ := strings.Cut(email, "@")
	if strings.HasPrefix(local, "+") {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO signup_risk_signals(user_id,related_user_id,signal)
		SELECT pair.user_id,pair.related_id,'similar_address' FROM (
			SELECT $1::uuid AS user_id, u.id AS related_id FROM users u
			WHERE u.id <> $1 AND lower(split_part(split_part(u.email,'@',1),'+',1)) =
				lower(split_part(split_part($2,'@',1),'+',1))
			AND lower(split_part(u.email,'@',2)) = lower(split_part($2,'@',2))
		) matches CROSS JOIN LATERAL (VALUES (matches.user_id,matches.related_id),
			(matches.related_id,matches.user_id)) pair(user_id,related_id)
		WHERE true ON CONFLICT DO NOTHING`, user, email)
	return err
}
