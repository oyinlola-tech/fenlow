package commands

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
)

func (a *Auth) BeginPasskeyRemoval(ctx context.Context, id uuid.UUID) (any, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return nil, "", err
	}
	var options any
	var token string
	err = a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil || len(u.credentials) == 0 {
			return appErrors.ErrInvalid
		}
		assertion, session, err := rp.BeginLogin(u, webauthn.WithUserVerification(protocol.VerificationRequired))
		if err != nil {
			return err
		}
		token, err = savePasskeyChallenge(ctx, tx, id, "delete", session)
		options = assertion
		return err
	})
	return options, token, err
}

func (a *Auth) FinishPasskeyRemoval(ctx context.Context, actor uuid.UUID, token string, request *http.Request) error {
	rp, err := a.relyingParty()
	if err != nil {
		return err
	}
	id, session, err := a.consumePasskeyChallenge(ctx, token, "delete")
	if err != nil || id != actor {
		return appErrors.ErrInvalid
	}
	return a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		credential, err := rp.FinishLogin(u, session, request)
		if err != nil || !credential.Flags.UserVerified {
			return appErrors.ErrUnauthenticated
		}
		if _, err := tx.Exec(ctx, "DELETE FROM customer_passkeys WHERE user_id=$1 AND credential_id=$2", id, credential.ID); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", id); err != nil {
			return err
		}
		return a.securityNotice(ctx, tx, id, "Fenlow passkey removed", "A passkey was removed from your account.")
	})
}

func (a *Auth) HasPasskey(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := a.Store.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_passkeys WHERE user_id=$1)", id).Scan(&exists)
	return exists, err
}

func (a *Auth) BeginPasskeyStepUp(ctx context.Context, id uuid.UUID) (any, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return nil, "", err
	}
	var options any
	var token string
	err = a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil || len(u.credentials) == 0 {
			return appErrors.ErrInvalid
		}
		assertion, session, err := rp.BeginLogin(u, webauthn.WithUserVerification(protocol.VerificationRequired))
		if err != nil {
			return err
		}
		token, err = savePasskeyChallenge(ctx, tx, id, "stepup", session)
		options = assertion
		return err
	})
	return options, token, err
}

func (a *Auth) FinishPasskeyStepUp(ctx context.Context, actor uuid.UUID, token, sessionToken string, request *http.Request) (string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return "", err
	}
	id, session, err := a.consumePasskeyChallenge(ctx, token, "stepup")
	if err != nil || id != actor {
		return "", appErrors.ErrInvalid
	}
	var proof string
	err = a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		credential, err := rp.FinishLogin(u, session, request)
		if err != nil || !credential.Flags.UserVerified {
			return appErrors.ErrUnauthenticated
		}
		raw, err := json.Marshal(credential)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "UPDATE customer_passkeys SET credential=$3,flags=$4 WHERE user_id=$1 AND credential_id=$2", id, credential.ID, raw, int(credential.Flags.ProtocolValue()))
		if err != nil || tag.RowsAffected() != 1 {
			return appErrors.ErrUnauthenticated
		}
		value, hash, err := lib.NewToken()
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO customer_security_proofs(token_hash,user_id,expires_at) VALUES ($1,$2,now()+interval '5 minutes')", hash, id)
		if err != nil {
			return err
		}
		if err := markSensitiveSession(ctx, tx, id, sessionToken); err != nil {
			return err
		}
		proof = value
		return nil
	})
	return proof, err
}
