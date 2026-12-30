package integrity

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
)

type unusedIOSKeys struct{}

func (unusedIOSKeys) SaveIOSKey(context.Context, []byte, []byte, []byte) (bool, error) {
	return false, errors.New("unused")
}

func (unusedIOSKeys) IOSKey(context.Context, []byte) ([]byte, uint32, error) {
	return nil, 0, errors.New("unused")
}

func (unusedIOSKeys) AdvanceIOSCounter(context.Context, []byte, uint32, uint32) (bool, error) {
	return false, errors.New("unused")
}

func TestIOSChallengeSingleUse(t *testing.T) {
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
	service, err := NewIOS("ABCDEFGHIJ.io.fenlow.app", unusedIOSKeys{}, cache)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	challenge, err := service.Issue(ctx, "assert")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.consume(ctx, challenge, "assert"); err != nil {
		t.Fatal(err)
	}
	if err := service.consume(ctx, challenge, "assert"); err == nil {
		t.Fatal("accepted a reused challenge")
	}
}

func TestIOSClientDataBindsRequest(t *testing.T) {
	first := string(IOSClientData("challenge", "POST", "/v1/auth/login", []byte("{}")))
	for _, data := range [][]byte{
		IOSClientData("other", "POST", "/v1/auth/login", []byte("{}")),
		IOSClientData("challenge", "GET", "/v1/auth/login", []byte("{}")),
		IOSClientData("challenge", "POST", "/v1/auth/register", []byte("{}")),
		IOSClientData("challenge", "POST", "/v1/auth/login", []byte("changed")),
	} {
		if string(data) == first {
			t.Fatal("request binding failed")
		}
	}
}
