package lib

import (
	"testing"
	"time"
)

func TestVerifyMFA(t *testing.T) {
	secret := []byte("12345678901234567890")
	now := time.Unix(59, 0)
	counter, valid := VerifyMFA(secret, "287082", -1, now)
	if !valid || counter != 1 {
		t.Fatalf("expected RFC test code, got %d %t", counter, valid)
	}
	if _, valid := VerifyMFA(secret, "287082", counter, now); valid {
		t.Fatal("replayed code accepted")
	}
	if _, valid := VerifyMFA(secret, "abcdef", -1, now); valid {
		t.Fatal("non-numeric code accepted")
	}
}
