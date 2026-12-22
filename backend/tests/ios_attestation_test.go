package tests

import (
	"bytes"
	"context"
	"sync"
	"testing"
)

func TestIOSAttestationCounterIsAtomic(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	id := bytes.Repeat([]byte{1}, 32)
	saved, err := store.SaveIOSKey(ctx, id, []byte("test public key"), []byte("test receipt"))
	if err != nil || !saved {
		t.Fatalf("save key: %v", err)
	}
	if saved, err := store.SaveIOSKey(ctx, id, []byte("other"), []byte("other")); err != nil || saved {
		t.Fatalf("duplicate key: %v", err)
	}
	var workers sync.WaitGroup
	results := make(chan bool, 2)
	for range 2 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			advanced, err := store.AdvanceIOSCounter(ctx, id, 0, 1)
			if err != nil {
				t.Error(err)
			}
			results <- advanced
		}()
	}
	workers.Wait()
	close(results)
	var successes int
	for advanced := range results {
		if advanced {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected one counter advance, got %d", successes)
	}
	if advanced, err := store.AdvanceIOSCounter(ctx, id, 1, 1); err != nil || advanced {
		t.Fatalf("accepted a repeated counter: %v", err)
	}
}
