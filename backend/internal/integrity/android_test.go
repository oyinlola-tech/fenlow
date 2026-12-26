package integrity

import (
	"encoding/base64"
	"strconv"
	"testing"
	"time"
)

func TestAndroidNonceBindsRequest(t *testing.T) {
	random := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	first, err := AndroidNonce(random, "POST", "/v1/auth/login", []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct{ method, path, body string }{
		{"GET", "/v1/auth/login", "{}"},
		{"POST", "/v1/auth/register", "{}"},
		{"POST", "/v1/auth/login", "{\"x\":1}"},
	} {
		next, err := AndroidNonce(random, input.method, input.path, []byte(input.body))
		if err != nil || next == first {
			t.Fatal("nonce did not bind request")
		}
	}
	if _, err := AndroidNonce("invalid", "POST", "/v1/auth/login", nil); err == nil {
		t.Fatal("accepted invalid random value")
	}
}

func TestAndroidVerdict(t *testing.T) {
	now := time.Now()
	a := Android{Package: "io.fenlow.app", Certificates: map[string]bool{"certificate": true}}
	var valid androidVerdict
	valid.Payload.Request.Package = a.Package
	valid.Payload.Request.Nonce = "nonce"
	valid.Payload.Request.Timestamp = strconv.FormatInt(now.UnixMilli(), 10)
	valid.Payload.App.Package = a.Package
	valid.Payload.App.Recognition = "PLAY_RECOGNIZED"
	valid.Payload.App.Certificates = []string{"certificate"}
	valid.Payload.Device.Recognition = []string{"MEETS_DEVICE_INTEGRITY"}
	if err := a.validate(valid, "nonce", now); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*androidVerdict){
		func(v *androidVerdict) { v.Payload.Request.Nonce = "other" },
		func(v *androidVerdict) { v.Payload.Request.Timestamp = "0" },
		func(v *androidVerdict) { v.Payload.App.Package = "other.app" },
		func(v *androidVerdict) { v.Payload.App.Recognition = "UNRECOGNIZED_VERSION" },
		func(v *androidVerdict) { v.Payload.App.Certificates = []string{"other"} },
		func(v *androidVerdict) { v.Payload.Device.Recognition = nil },
	} {
		invalid := valid
		mutate(&invalid)
		if a.validate(invalid, "nonce", now) == nil {
			t.Fatal("accepted invalid verdict")
		}
	}
}
