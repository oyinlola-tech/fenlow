package requestmeta

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var ErrAttestation = errors.New("invalid attestation")

type Attestation struct {
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	Source   Source `json:"source"`
	Method   string `json:"htm"`
	Path     string `json:"htu"`
	BodyHash string `json:"body_sha256"`
	Expires  int64  `json:"exp"`
	Issued   int64  `json:"iat"`
	ID       string `json:"jti"`
}

func VerifyAttestation(token string, key ed25519.PublicKey, issuer string, source Source, method, path string, body []byte, now time.Time) (Attestation, error) {
	var claims Attestation
	parts := strings.Split(token, ".")
	if len(token) > 4096 || len(parts) != 3 || len(key) != ed25519.PublicKeySize || issuer == "" {
		return claims, ErrAttestation
	}
	header, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return claims, ErrAttestation
	}
	var alg struct {
		Algorithm string `json:"alg"`
	}
	if json.Unmarshal(header, &alg) != nil || alg.Algorithm != "EdDSA" {
		return claims, ErrAttestation
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !ed25519.Verify(key, []byte(parts[0]+"."+parts[1]), signature) {
		return claims, ErrAttestation
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &claims) != nil {
		return claims, ErrAttestation
	}
	hash := sha256.Sum256(body)
	if (source != Mobile && source != Desktop) || claims.Source != source || claims.Issuer != issuer ||
		claims.Audience != "fenlow-api" || claims.Method != method || claims.Path != path ||
		claims.BodyHash != hex.EncodeToString(hash[:]) || claims.ID == "" || len(claims.ID) > 128 ||
		claims.Issued > now.Unix() || claims.Expires <= now.Unix() || claims.Expires-claims.Issued > 120 {
		return claims, ErrAttestation
	}
	return claims, nil
}
