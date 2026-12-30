package integrity

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2/google"
)

var ErrIntegrity = errors.New("invalid device integrity proof")

var packagePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)

type Android struct {
	Package      string
	Certificates map[string]bool
	client       *http.Client
}

func NewAndroid(ctx context.Context, packageName string, certificates []string) (*Android, error) {
	if !packagePattern.MatchString(packageName) || len(certificates) == 0 {
		return nil, ErrIntegrity
	}
	certs := make(map[string]bool)
	for _, certificate := range certificates {
		raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(strings.TrimSpace(certificate), "="))
		if err != nil || len(raw) != sha256.Size {
			return nil, ErrIntegrity
		}
		certs[base64.RawURLEncoding.EncodeToString(raw)] = true
	}
	client, err := google.DefaultClient(ctx, "https://www.googleapis.com/auth/playintegrity")
	if err != nil {
		return nil, err
	}
	client.Timeout = 15 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Android{Package: packageName, Certificates: certs, client: client}, nil
}

func AndroidNonce(random, method, path string, body []byte) (string, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(random)
	if err != nil || len(decoded) != 32 {
		return "", ErrIntegrity
	}
	bodyHash := sha256.Sum256(body)
	value := random + "\n" + method + "\n" + path + "\n" + hex.EncodeToString(bodyHash[:])
	digest := sha256.Sum256([]byte(value))
	return base64.RawURLEncoding.EncodeToString(digest[:]), nil
}

type androidVerdict struct {
	Payload struct {
		Request struct {
			Package   string `json:"requestPackageName"`
			Nonce     string `json:"nonce"`
			Timestamp string `json:"timestampMillis"`
		} `json:"requestDetails"`
		App struct {
			Package      string   `json:"packageName"`
			Recognition  string   `json:"appRecognitionVerdict"`
			Certificates []string `json:"certificateSha256Digest"`
		} `json:"appIntegrity"`
		Device struct {
			Recognition []string `json:"deviceRecognitionVerdict"`
		} `json:"deviceIntegrity"`
	} `json:"tokenPayloadExternal"`
}

func (a *Android) Verify(ctx context.Context, token, random, method, path string, body []byte, now time.Time) error {
	if a == nil || token == "" || len(token) > 16384 {
		return ErrIntegrity
	}
	nonce, err := AndroidNonce(random, method, path, body)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]string{"integrity_token": token})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("https://playintegrity.googleapis.com/v1/%s:decodeIntegrityToken", a.Package), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := a.client.Do(request)
	if err != nil {
		return ErrIntegrity
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return ErrIntegrity
	}
	var verdict androidVerdict
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&verdict); err != nil {
		return ErrIntegrity
	}
	return a.validate(verdict, nonce, now)
}

func (a *Android) validate(verdict androidVerdict, nonce string, now time.Time) error {
	p := verdict.Payload
	millis, err := strconv.ParseInt(p.Request.Timestamp, 10, 64)
	if err != nil || millis < now.Add(-2*time.Minute).UnixMilli() || millis > now.Add(10*time.Second).UnixMilli() ||
		p.Request.Package != a.Package || p.App.Package != a.Package || p.App.Recognition != "PLAY_RECOGNIZED" ||
		subtle.ConstantTimeCompare([]byte(p.Request.Nonce), []byte(nonce)) != 1 {
		return ErrIntegrity
	}
	certificateOK := len(p.App.Certificates) > 0
	for _, cert := range p.App.Certificates {
		if !a.Certificates[strings.TrimRight(cert, "=")] {
			certificateOK = false
		}
	}
	for _, device := range p.Device.Recognition {
		if device == "MEETS_DEVICE_INTEGRITY" && certificateOK {
			return nil
		}
	}
	return ErrIntegrity
}
