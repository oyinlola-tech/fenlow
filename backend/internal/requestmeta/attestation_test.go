package requestmeta

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"
)

func TestAttestationBinding(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	body := []byte(`{"email":"person@example.com"}`)
	hash := sha256.Sum256(body)
	claims := Attestation{Issuer: "broker", Audience: "fenlow-api", Source: Mobile,
		Method: "POST", Path: "/v1/auth/login", BodyHash: hex.EncodeToString(hash[:]),
		Issued: now.Unix(), Expires: now.Add(time.Minute).Unix(), ID: "unique"}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	unsigned := encode([]byte(`{"alg":"EdDSA"}`)) + "." + encode(payload)
	token := unsigned + "." + encode(ed25519.Sign(private, []byte(unsigned)))
	for _, tc := range []struct {
		name         string
		source       Source
		method, path string
		body         []byte
		at           time.Time
		token        string
		valid        bool
	}{
		{"valid", Mobile, "POST", claims.Path, body, now, token, true},
		{"wrong source", Desktop, "POST", claims.Path, body, now, token, false},
		{"wrong method", Mobile, "GET", claims.Path, body, now, token, false},
		{"wrong path", Mobile, "POST", "/v1/auth/register", body, now, token, false},
		{"wrong body", Mobile, "POST", claims.Path, nil, now, token, false},
		{"expired", Mobile, "POST", claims.Path, body, now.Add(time.Minute), token, false},
		{"forged", Mobile, "POST", claims.Path, body, now, unsigned + ".AAAA", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := VerifyAttestation(tc.token, public, "broker", tc.source, tc.method, tc.path, tc.body, tc.at)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v error=%v", tc.valid, err)
			}
		})
	}
}
