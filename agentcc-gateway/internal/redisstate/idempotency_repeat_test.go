package redisstate

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

// The Redis client sends SET NX again when the connection drops before its
// answer, and then finds the first one's entry. That entry is the request's own.
func TestRedisIdempotencyClaimKnowsItsOwnEntry(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR is not set")
	}
	client, err := NewClient(Config{Address: addr, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	store := NewRedisIdempotencyStore(client, fmt.Sprintf("test:idem:%d:", time.Now().UnixNano()))
	ctx := context.Background()
	defer client.Redis().Del(ctx, store.storageKey("org", "key"))
	for i, want := range []bool{true, true} {
		if _, claimed, err := store.Claim(ctx, "org", "key", "body", "me"); err != nil || claimed != want {
			t.Fatalf("claim %d = %v, %v, want %v", i, claimed, err, want)
		}
	}
	if e, claimed, err := store.Claim(ctx, "org", "key", "body", "someone else"); err != nil || claimed || e.Owner != "me" {
		t.Errorf("another request's claim = %+v, %v, %v, want it refused", e, claimed, err)
	}
	if err := store.Finish(ctx, "org", "key", "me", IdempotencyEntry{Status: 200}); err != nil {
		t.Fatal(err)
	}
	if e, claimed, err := store.Claim(ctx, "org", "key", "body", "me"); err != nil || claimed || e.State != IdempotencyFinished {
		t.Errorf("a claim of the finished request = %+v, %v, %v, want its outcome", e, claimed, err)
	}
}
