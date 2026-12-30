package routing

import (
	"testing"

	"fenlow/backend/internal/enums"
	"fenlow/backend/internal/storage"
)

type testProvider struct {
	storage.Provider
	bucket string
}

func (p *testProvider) Bucket() string { return p.bucket }

func TestRoutingRequiresMatchingProviderAndBucket(t *testing.T) {
	r2 := &testProvider{bucket: "r2-bucket"}
	b2 := &testProvider{bucket: "b2-bucket"}
	router, err := New(enums.StorageR2, r2, b2)
	if err != nil {
		t.Fatal(err)
	}
	provider, primary := router.Primary()
	if provider != enums.StorageR2 || primary != r2 {
		t.Fatal("unexpected primary")
	}
	client, err := router.For(enums.StorageB2, b2.bucket)
	if err != nil || client != b2 {
		t.Fatal("expected configured B2 provider")
	}
	if _, err := router.For(enums.StorageB2, r2.bucket); err == nil {
		t.Fatal("accepted mismatched bucket")
	}
	if _, err := New(enums.StorageR2, nil, b2); err == nil {
		t.Fatal("accepted missing primary")
	}
}
