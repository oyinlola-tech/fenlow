package middleware

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"fenlow/backend/internal/configs"
	"fenlow/backend/internal/requestmeta"
)

func TestNativeAttestationReplay(t *testing.T) {
	address := os.Getenv("REDIS_URL")
	if address == "" {
		t.Skip("REDIS_URL is required")
	}
	options, err := redis.ParseURL(address)
	if err != nil {
		t.Fatal(err)
	}
	cache := redis.NewClient(options)
	defer func() { _ = cache.Close() }()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"email":"person@example.com"}`
	hash := sha256.Sum256([]byte(body))
	id := uuid.NewString()
	now := time.Now()
	claims := requestmeta.Attestation{Issuer: "broker", Audience: "fenlow-api", Source: requestmeta.Mobile,
		Method: "POST", Path: "/v1/auth/login", BodyHash: hex.EncodeToString(hash[:]),
		Issued: now.Unix(), Expires: now.Add(time.Minute).Unix(), ID: id}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	unsigned := encode([]byte(`{"alg":"EdDSA"}`)) + "." + encode(payload)
	token := unsigned + "." + encode(ed25519.Sign(private, []byte(unsigned)))
	handler := AuthChallenge(&challengeStub{}, configs.RequestSecurity{AttestationKey: public, AttestationIssuer: "broker"}, cache)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for _, status := range []int{http.StatusNoContent, http.StatusForbidden} {
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(body))
		req.Header.Set("X-Fenlow-Attestation", token)
		req = req.WithContext(requestmeta.With(context.Background(), &requestmeta.Request{Source: requestmeta.Mobile}))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("got %d want %d", res.Code, status)
		}
	}
}
