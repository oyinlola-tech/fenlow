package commands

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fenlow/backend/internal/constants"
	"fenlow/backend/internal/databases/dbgen"
	appErrors "fenlow/backend/internal/errors"
	"fenlow/backend/internal/lib"
)

type passkeyUser struct {
	id          uuid.UUID
	email       string
	name        string
	credentials []webauthn.Credential
}

func (u passkeyUser) WebAuthnID() []byte                         { return u.id[:] }
func (u passkeyUser) WebAuthnName() string                       { return u.email }
func (u passkeyUser) WebAuthnDisplayName() string                { return u.name }
func (u passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

func (a *Auth) relyingParty() (*webauthn.WebAuthn, error) {
	origin := strings.TrimRight(a.WebURL, "/")
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "https" && parsed.Hostname() != "localhost") {
		return nil, appErrors.Unavailable
	}
	return webauthn.New(&webauthn.Config{
		RPID: parsed.Hostname(), RPDisplayName: "Fenlow", RPOrigins: []string{origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{UserVerification: protocol.VerificationRequired},
	})
}

func loadPasskeyUser(ctx context.Context, tx pgx.Tx, id uuid.UUID) (passkeyUser, error) {
	var u passkeyUser
	u.id = id
	if err := tx.QueryRow(ctx, "SELECT email,display_name FROM users WHERE id=$1 AND verified_at IS NOT NULL", id).Scan(&u.email, &u.name); err != nil {
		return u, err
	}
	rows, err := tx.Query(ctx, "SELECT credential,flags FROM customer_passkeys WHERE user_id=$1 ORDER BY created_at", id)
	if err != nil {
		return u, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var flags uint8
		if err := rows.Scan(&raw, &flags); err != nil {
			return u, err
		}
		var c webauthn.Credential
		if err := json.Unmarshal(raw, &c); err != nil {
			return u, err
		}
		c.Flags = webauthn.NewCredentialFlags(protocol.AuthenticatorFlags(flags))
		u.credentials = append(u.credentials, c)
	}
	return u, rows.Err()
}

func savePasskeyChallenge(ctx context.Context, tx pgx.Tx, id uuid.UUID, purpose string, session *webauthn.SessionData) (string, error) {
	token, hash, err := lib.NewToken()
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, "INSERT INTO customer_webauthn_challenges(token_hash,user_id,purpose,session_data,expires_at) VALUES ($1,$2,$3,$4,now()+interval '5 minutes')", hash, id, purpose, raw)
	return token, err
}

func (a *Auth) consumePasskeyChallenge(ctx context.Context, token, purpose string) (uuid.UUID, webauthn.SessionData, error) {
	var id uuid.UUID
	var session webauthn.SessionData
	if token == "" || len(token) > 256 {
		return id, session, appErrors.Invalid
	}
	var raw []byte
	err := a.Store.Pool.QueryRow(ctx, "DELETE FROM customer_webauthn_challenges WHERE token_hash=$1 AND purpose=$2 AND expires_at>now() RETURNING user_id,session_data", lib.TokenHash(token), purpose).Scan(&id, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return id, session, appErrors.Invalid
	}
	if err != nil {
		return id, session, err
	}
	err = json.Unmarshal(raw, &session)
	return id, session, err
}

func savePasskey(ctx context.Context, tx pgx.Tx, id uuid.UUID, credential *webauthn.Credential) error {
	raw, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO customer_passkeys(credential_id,user_id,credential,flags) VALUES ($1,$2,$3,$4)", credential.ID, id, raw, int(credential.Flags.ProtocolValue()))
	return err
}

