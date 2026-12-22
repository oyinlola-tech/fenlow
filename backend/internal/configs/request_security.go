package configs

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"

	"fenlow/backend/internal/integrity"
)

type RequestSecurity struct {
	AndroidIntegrity  *integrity.Android
	IOS               *integrity.IOS
	AttestationKey    ed25519.PublicKey
	AttestationIssuer string
	ServiceIdentity   string
	AuthAttempts      int64
	AcceptedVersions  map[string]struct{}
}

func LoadRequestSecurity() (RequestSecurity, error) {
	c := RequestSecurity{AuthAttempts: 30, AttestationIssuer: os.Getenv("FENLOW_ATTESTATION_ISSUER"), ServiceIdentity: os.Getenv("FENLOW_SERVICE_IDENTITY")}
	androidPackage := os.Getenv("FENLOW_ANDROID_PACKAGE")
	androidCerts := os.Getenv("FENLOW_ANDROID_CERTIFICATES")
	if androidPackage != "" || androidCerts != "" {
		var err error
		c.AndroidIntegrity, err = integrity.NewAndroid(context.Background(), androidPackage, strings.Split(androidCerts, ","))
		if err != nil {
			return c, fmt.Errorf("invalid Android integrity configuration: %w", err)
		}
	}
	c.AcceptedVersions = make(map[string]struct{})
	for _, version := range strings.Split(os.Getenv("FENLOW_ACCEPTED_CLIENT_VERSIONS"), ",") {
		if version = strings.TrimSpace(version); version != "" {
			c.AcceptedVersions[version] = struct{}{}
		}
	}
	if value := os.Getenv("FENLOW_AUTH_ATTEMPTS_PER_MINUTE"); value != "" {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < 1 {
			return c, fmt.Errorf("invalid FENLOW_AUTH_ATTEMPTS_PER_MINUTE")
		}
		c.AuthAttempts = n
	}
	raw := os.Getenv("FENLOW_ATTESTATION_PUBLIC_KEY")
	if raw == "" && c.AttestationIssuer == "" {
		return c, nil
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(key) != ed25519.PublicKeySize || c.AttestationIssuer == "" {
		return c, fmt.Errorf("native attestation requires a base64 Ed25519 public key and issuer")
	}
	c.AttestationKey = key
	return c, nil
}

func (c RequestSecurity) AcceptsVersion(version string) bool {
	if len(c.AcceptedVersions) == 0 {
		return true
	}
	_, ok := c.AcceptedVersions[version]
	return ok
}
