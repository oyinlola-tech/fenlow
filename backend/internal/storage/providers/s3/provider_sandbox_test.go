package s3_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"fenlow/backend/internal/storage/providers/b2"
	"fenlow/backend/internal/storage/providers/r2"
	"fenlow/backend/internal/storage/providers/s3"
)

func sandboxClient(t *testing.T) *s3.Client {
	t.Helper()
	var client *s3.Client
	var err error
	switch os.Getenv("FENLOW_SANDBOX_PROVIDER") {
	case "r2":
		client, err = r2.New(os.Getenv("R2_ACCOUNT_ID"), os.Getenv("R2_BUCKET"),
			os.Getenv("R2_ACCESS_KEY"), os.Getenv("R2_SECRET_KEY"))
	case "b2":
		client, err = b2.New(os.Getenv("B2_REGION"), os.Getenv("B2_BUCKET"),
			os.Getenv("B2_ACCESS_KEY"), os.Getenv("B2_SECRET_KEY"))
	default:
		t.Fatal("unsupported sandbox provider")
	}
	if err != nil {
		t.Fatal("invalid sandbox provider configuration")
	}
	return client
}

func sandboxTransfer(t *testing.T, ctx context.Context, method, target string, body []byte) []byte {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		t.Fatal("could not create signed request")
	}
	response, err := (&http.Client{Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}).Do(req)
	if err != nil {
		t.Fatal("signed request failed")
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		t.Fatalf("signed request returned status %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		t.Fatal("could not read signed response")
	}
	return data
}

func sandboxCORS(t *testing.T, ctx context.Context, target, method string) {
	t.Helper()
	origin := os.Getenv("FENLOW_SANDBOX_WEB_ORIGIN")
	if origin == "" {
		t.Fatal("sandbox web origin is required")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodOptions, target, nil)
	if err != nil {
		t.Fatal("could not create sandbox preflight")
	}
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", method)
	response, err := (&http.Client{Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}).Do(req)
	if err != nil {
		t.Fatal("sandbox CORS preflight failed")
	}
	defer func() { _ = response.Body.Close() }()
	allowed := response.Header.Get("Access-Control-Allow-Origin")
	methods := "," + strings.ReplaceAll(response.Header.Get("Access-Control-Allow-Methods"), " ", "") + ","
	if response.StatusCode < 200 || response.StatusCode >= 300 || (allowed != origin && allowed != "*") ||
		(!strings.Contains(methods, ","+method+",") && !strings.Contains(methods, ",*,")) {
		t.Fatalf("sandbox CORS preflight rejected %s", method)
	}
}

func TestProviderSandboxMultipart(t *testing.T) {
	if os.Getenv("FENLOW_RUN_PROVIDER_SANDBOX") != "1" {
		t.Skip("requires an explicitly configured provider sandbox")
	}
	client := sandboxClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		t.Fatal("could not generate sandbox object key")
	}
	key := "fenlow-sandbox-check/" + hex.EncodeToString(random)
	cleanup := func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()
		if err := client.DeleteObject(cleanupCtx, key); err != nil {
			t.Error("sandbox object cleanup failed")
		}
	}
	defer cleanup()
	abandoned, err := client.StartMultipart(ctx, key)
	if err != nil {
		t.Fatal("could not start sandbox abort check")
	}
	if err := client.AbortMultipart(ctx, key, abandoned); err != nil {
		t.Fatal("could not abort sandbox multipart upload")
	}
	id, err := client.StartMultipart(ctx, key)
	if err != nil {
		t.Fatal("could not start sandbox multipart upload")
	}
	completed := false
	defer func() {
		if !completed {
			cleanupCtx, stop := context.WithTimeout(context.Background(), 30*time.Second)
			defer stop()
			if err := client.AbortMultipart(cleanupCtx, key, id); err != nil {
				t.Error("sandbox multipart cleanup failed")
			}
		}
	}()
	body := []byte("Fenlow provider sandbox integrity check")
	signed, err := client.SignPart(key, id, 1, int64(len(body)), 2*time.Minute, time.Now())
	if err != nil {
		t.Fatal("could not sign sandbox part")
	}
	sandboxCORS(t, ctx, signed, http.MethodPut)
	sandboxTransfer(t, ctx, http.MethodPut, signed, body)
	parts, err := client.ListParts(ctx, key, id)
	if err != nil || len(parts) != 1 || parts[0].Number != 1 || parts[0].Size != int64(len(body)) {
		t.Fatal("sandbox part listing did not match")
	}
	if err := client.CompleteMultipart(ctx, key, id, parts); err != nil {
		t.Fatal("could not complete sandbox multipart upload")
	}
	completed = true
	size, err := client.ObjectSize(ctx, key)
	if err != nil || size != int64(len(body)) {
		t.Fatal("sandbox object size did not match")
	}
	signed, err = client.SignGet(key, 2*time.Minute, time.Now())
	if err != nil {
		t.Fatal("could not sign sandbox download")
	}
	sandboxCORS(t, ctx, signed, http.MethodGet)
	if !bytes.Equal(sandboxTransfer(t, ctx, http.MethodGet, signed, nil), body) {
		t.Fatal("sandbox object content did not match")
	}
}
