package workers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2/google"

	"fenlow/backend/internal/lib"
	"fenlow/backend/internal/repositories"
)

type NativePush struct {
	client *http.Client
	url    string
}

func NewNativePush(ctx context.Context, project string) (*NativePush, error) {
	if project == "" {
		return nil, nil
	}
	client, err := google.DefaultClient(ctx, "https://www.googleapis.com/auth/firebase.messaging")
	if err != nil {
		return nil, fmt.Errorf("configure FCM credentials: %w", err)
	}
	client.Timeout = 20 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &NativePush{client: client, url: "https://fcm.googleapis.com/v1/projects/" + project + "/messages:send"}, nil
}

func (p *NativePush) Send(ctx context.Context, store *repositories.Store, ciphertext []byte) (bool, bool) {
	if p == nil || len(store.MessageKey) != 32 {
		return false, false
	}
	token, err := lib.Open(lib.CustomerAuthenticatorKey(store.MessageKey), ciphertext)
	if err != nil {
		return false, false
	}
	body, err := json.Marshal(map[string]any{"message": map[string]any{
		"token":        string(token),
		"notification": map[string]string{"title": "Fenlow", "body": "You have an unread workspace message."},
	}})
	if err != nil {
		return false, false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(body))
	if err != nil {
		return false, false
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := p.client.Do(req)
	if err != nil {
		return false, false
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return true, false
	}
	var failure struct {
		Error struct {
			Details []struct {
				Type string `json:"@type"`
				Code string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&failure) == nil {
		for _, detail := range failure.Error.Details {
			if detail.Type == "type.googleapis.com/google.firebase.fcm.v1.FcmError" && detail.Code == "UNREGISTERED" {
				return false, true
			}
		}
	}
	return false, false
}
