package lib

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestMessageKeyRotation(t *testing.T) {
	legacy := []byte("01234567890123456789012345678901")
	first := []byte("abcdefghijklmnopqrstuvwxyz123456")
	second := []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ123456")
	encoded, err := json.Marshal(map[string]string{
		"first":  base64.StdEncoding.EncodeToString(first),
		"second": base64.StdEncoding.EncodeToString(second),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FENLOW_MESSAGE_KEYS", string(encoded))
	t.Setenv("FENLOW_MESSAGE_ACTIVE_KEY", "first")
	keys, err := LoadMessageKeys(legacy)
	if err != nil {
		t.Fatal(err)
	}
	old, err := LegacyMessageKeys(legacy).Seal("legacy")
	if err != nil {
		t.Fatal(err)
	}
	one, err := keys.Seal("first")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FENLOW_MESSAGE_ACTIVE_KEY", "second")
	keys, err = LoadMessageKeys(legacy)
	if err != nil {
		t.Fatal(err)
	}
	two, err := keys.Seal("second")
	if err != nil {
		t.Fatal(err)
	}
	for ciphertext, expected := range map[string]string{old: "legacy", one: "first", two: "second"} {
		got, err := keys.Open(ciphertext, true)
		if err != nil || got != expected {
			t.Fatalf("could not read %s: %v", expected, err)
		}
	}
	if _, err := keys.Open("v1.missing.AAAA", true); err == nil {
		t.Fatal("accepted unknown key")
	}
	t.Setenv("FENLOW_MESSAGE_ACTIVE_KEY", "")
	readOnly, err := LoadMessageKeys(legacy)
	if err != nil || readOnly.Prefix() != "" {
		t.Fatal("expected read-only key configuration")
	}
	if got, err := readOnly.Open(two, true); err != nil || got != "second" {
		t.Fatal("read-only configuration cannot read versioned message")
	}
}

func TestMessageKeyConfigurationRejectsMissingActiveKey(t *testing.T) {
	t.Setenv("FENLOW_MESSAGE_KEYS", `{"first":"invalid"}`)
	t.Setenv("FENLOW_MESSAGE_ACTIVE_KEY", "first")
	if _, err := LoadMessageKeys(make([]byte, 32)); err == nil {
		t.Fatal("accepted invalid key")
	}
	t.Setenv("FENLOW_MESSAGE_KEYS", `{}`)
	if _, err := LoadMessageKeys(make([]byte, 32)); err == nil {
		t.Fatal("accepted missing active key")
	}
}
