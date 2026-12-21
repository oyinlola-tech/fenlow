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

func (a *Auth) BeginPasskeyRegistration(ctx context.Context, id uuid.UUID, password, code string) (any, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return nil, "", err
	}
	var options any
	var token string
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := a.lockCustomer(ctx, q, tx, id, password); err != nil {
			return err
		}
		if err := a.verifyCustomerMFA(ctx, tx, id, code); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		if len(u.credentials) != 0 {
			return appErrors.Conflict
		}
		creation, session, err := rp.BeginRegistration(u, webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired))
		if err != nil {
			return err
		}
		token, err = savePasskeyChallenge(ctx, tx, id, "register", session)
		options = creation
		return err
	})
	return options, token, err
}

func (a *Auth) BeginPasskeyLogin(ctx context.Context, email, password, code string) (any, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return nil, "", err
	}
	var options any
	var token string
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		user, err := q.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
		if err != nil || !user.VerifiedAt.Valid {
			return appErrors.Unauthenticated
		}
		if _, err := a.lockCustomer(ctx, q, tx, user.ID, password); err != nil {
			return err
		}
		var totp bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM customer_totp WHERE user_id=$1 AND confirmed)", user.ID).Scan(&totp); err != nil {
			return err
		}
		if totp {
			if err := a.verifyCustomerMFA(ctx, tx, user.ID, code); err != nil {
				return err
			}
		}
		u, err := loadPasskeyUser(ctx, tx, user.ID)
		if err != nil || len(u.credentials) == 0 {
			return appErrors.Unauthenticated
		}
		assertion, session, err := rp.BeginLogin(u, webauthn.WithUserVerification(protocol.VerificationRequired))
		if err != nil {
			return err
		}
		token, err = savePasskeyChallenge(ctx, tx, user.ID, "login", session)
		options = assertion
		return err
	})
	return options, token, err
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

func (a *Auth) FinishPasskeyRegistration(ctx context.Context, actor uuid.UUID, token string, request *http.Request) error {
	rp, err := a.relyingParty()
	if err != nil {
		return err
	}
	id, session, err := a.consumePasskeyChallenge(ctx, token, "register")
	if err != nil || id != actor {
		return appErrors.Invalid
	}
	return a.Store.Transaction(ctx, func(_ *dbgen.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		if len(u.credentials) != 0 {
			return appErrors.Conflict
		}
		credential, err := rp.FinishRegistration(u, session, request)
		if err != nil {
			return appErrors.Invalid
		}
		if !credential.Flags.UserVerified {
			return appErrors.Invalid
		}
		if err := savePasskey(ctx, tx, id, credential); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", id); err != nil {
			return err
		}
		return a.securityNotice(ctx, tx, id, "Fenlow passkey added", "A passkey was added to your account.")
	})
}

func (a *Auth) FinishPasskeyLogin(ctx context.Context, token string, request *http.Request) (string, string, error) {
	rp, err := a.relyingParty()
	if err != nil {
		return "", "", err
	}
	id, session, err := a.consumePasskeyChallenge(ctx, token, "login")
	if err != nil {
		return "", "", err
	}
	var result, device string
	err = a.Store.Transaction(ctx, func(q *dbgen.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
			return err
		}
		u, err := loadPasskeyUser(ctx, tx, id)
		if err != nil {
			return err
		}
		credential, err := rp.FinishLogin(u, session, request)
		if err != nil || !credential.Flags.UserVerified {
			return appErrors.Unauthenticated
		}
		raw, err := json.Marshal(credential)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "UPDATE customer_passkeys SET credential=$3,flags=$4 WHERE user_id=$1 AND credential_id=$2", id, credential.ID, raw, int(credential.Flags.ProtocolValue()))
		if err != nil || tag.RowsAffected() != 1 {
			return appErrors.Unauthenticated
		}
		value, hash, err := lib.NewToken()
		if err != nil {
			return err
		}
		if err := q.CreateSession(ctx, dbgen.CreateSessionParams{TokenHash: hash, UserID: id, ExpiresAt: time.Now().Add(constants.SessionDuration)}); err != nil {
			return err
		}
		device, err = issueTrustedDevice(ctx, tx, id)
		if err != nil {
			return err
		}
		result = value
		return nil
	})
	return result, device, err
}
